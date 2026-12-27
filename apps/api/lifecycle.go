package main

import (
	"database/sql"
	"net/http"
	"time"
)

func lifecycleRoutes(m *http.ServeMux) {
	m.HandleFunc("/v1/registration-action", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		if id == "" || r.Method != "POST" {
			fail(w, 401, "Sign in required")
			return
		}
		var b struct{ Match, User, Action string }
		if !body(r, &b) {
			fail(w, 400, "Invalid request")
			return
		}
		tx, e := db.Begin()
		if e != nil {
			fail(w, 500, "Transaction failed")
			return
		}
		defer tx.Rollback()
		var owner, state string
		var capacity int
		var kickoff time.Time
		if tx.QueryRow("SELECT coalesce(organizer::text,''),state,capacity,kickoff FROM matches WHERE id::text=$1 FOR UPDATE", b.Match).Scan(&owner, &state, &capacity, &kickoff) != nil {
			fail(w, 404, "Match unavailable")
			return
		}
		target := b.User
		if b.Action == "withdraw" {
			target = id
			if state != "open" || time.Now().After(kickoff) {
				fail(w, 409, "Withdrawals are closed")
				return
			}
		} else if !canManageOwner(id, owner) {
			fail(w, 403, "Match access denied")
			return
		}
		var status string
		if tx.QueryRow("SELECT status FROM registrations WHERE match_id::text=$1 AND user_id::text=$2 FOR UPDATE", b.Match, target).Scan(&status) != nil {
			fail(w, 404, "Registration unavailable")
			return
		}
		next := ""
		switch b.Action {
		case "withdraw":
			if status != "confirmed" && status != "pending" && status != "waitlisted" {
				fail(w, 409, "Invalid status")
				return
			}
			next = "withdrawn"
		case "approve", "promote":
			if state != "open" || (status != "pending" && status != "waitlisted") {
				fail(w, 409, "Registration cannot be approved")
				return
			}
			var available bool
			if tx.QueryRow(`SELECT player_available_at($1::uuid,kickoff,kickoff+minutes*interval '1 minute',$3)
			 FROM matches WHERE id::text=$2`, target, b.Match, cityZone()).Scan(&available) != nil || !available {
				fail(w, 409, "Player has conflicting availability")
				return
			}
			var n int
			tx.QueryRow("SELECT count(*) FROM registrations WHERE match_id=$1 AND status='confirmed'", b.Match).Scan(&n)
			if n >= capacity {
				fail(w, 409, "Match is full")
				return
			}
			next = "confirmed"
		case "reject":
			if status != "pending" && status != "waitlisted" {
				fail(w, 409, "Invalid status")
				return
			}
			next = "rejected"
		default:
			fail(w, 400, "Unknown action")
			return
		}
		if _, e = tx.Exec("UPDATE registrations SET status=$1 WHERE match_id::text=$2 AND user_id::text=$3", next, b.Match, target); e != nil {
			fail(w, 500, "Update failed")
			return
		}
		if next == "confirmed" {
			var charge int64
			tx.QueryRow("SELECT cost FROM matches WHERE id=$1", b.Match).Scan(&charge)
			var n int
			tx.QueryRow("SELECT count(*)-1 FROM registrations WHERE match_id=$1 AND status='confirmed'", b.Match).Scan(&n)
			var share sql.NullInt64
			tx.QueryRow("SELECT (shares->>$2::int)::bigint FROM cost_breakdowns WHERE match_id=$1", b.Match, n).Scan(&share)
			if share.Valid {
				charge = share.Int64
			}
			if _, e = tx.Exec("UPDATE registrations SET charge=coalesce(charge,$1) WHERE match_id::text=$2 AND user_id::text=$3", charge, b.Match, target); e != nil {
				fail(w, 500, "Charge failed")
				return
			}
		}
		if _, e = tx.Exec("INSERT INTO notifications(user_id,message) VALUES($1,$2)", target, "Registration status: "+next); e != nil {
			fail(w, 500, "Notification failed")
			return
		}
		if _, e = tx.Exec("INSERT INTO audit(actor,action,detail) VALUES($1,'registration.updated',$2)", id, mustJSON(b)); e != nil || tx.Commit() != nil {
			fail(w, 500, "Commit failed")
			return
		}
		send(w, map[string]string{"status": next})
	})
	m.HandleFunc("/v1/manage-roster", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		role := roleOf(id)
		if role != "organizer" && role != "admin" {
			fail(w, 403, "Organizer required")
			return
		}
		rows(w, `SELECT r.match_id::text AS match,r.user_id::text AS id,p.name,r.status,r.payment,r.attendance FROM registrations r JOIN profiles p ON p.user_id=r.user_id JOIN matches m ON m.id=r.match_id WHERE can_manage_owner($1,m.organizer::text) ORDER BY m.kickoff,r.created_at`, id)
	})
}
