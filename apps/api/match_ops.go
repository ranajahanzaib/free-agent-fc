package main

import (
	"freeagentfc/internal/reliability"
	"net/http"
	"time"
)

func playerReliability(id string) (reliability.Score, error) {
	rs, e := db.Query("SELECT r.attendance,m.kickoff FROM registrations r JOIN matches m ON m.id=r.match_id WHERE r.user_id::text=$1 AND m.kickoff<now() AND m.state<>'cancelled' AND r.status='confirmed' AND NOT EXISTS(SELECT 1 FROM attendance_disputes d WHERE d.match_id=r.match_id AND d.user_id=r.user_id AND d.status='open') ORDER BY m.kickoff DESC", id)
	if e != nil {
		return reliability.Score{}, e
	}
	defer rs.Close()
	var records []reliability.Record
	for rs.Next() {
		var v reliability.Record
		if e = rs.Scan(&v.Status, &v.Date); e != nil {
			return reliability.Score{}, e
		}
		records = append(records, v)
	}
	if e = rs.Err(); e != nil {
		return reliability.Score{}, e
	}
	return reliability.Calculate(records, time.Now()), nil
}

func matchOps(m *http.ServeMux) {
	m.HandleFunc("/v1/confirm-reservation", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		role := roleOf(id)
		if r.Method != "POST" || (role != "organizer" && role != "admin") {
			fail(w, 403, "Organizer required")
			return
		}
		var b struct{ Match, Reference string }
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
		res, e := tx.Exec(`UPDATE reservations p SET confirmed=true,external_reference=$3 FROM matches m WHERE p.match_id=m.id
		 AND m.id::text=$1 AND can_manage_owner($2,m.organizer::text)`, b.Match, id, b.Reference)
		if e != nil {
			fail(w, 500, "Confirmation failed")
			return
		}
		if n, _ := res.RowsAffected(); n == 0 {
			fail(w, 404, "Reservation unavailable")
			return
		}
		if _, e = tx.Exec("INSERT INTO audit(actor,action,detail) VALUES($1,'reservation.confirmed',jsonb_build_object('match',$2::text))", id, b.Match); e != nil || tx.Commit() != nil {
			fail(w, 500, "Commit failed")
			return
		}
		send(w, true)
	})
	m.HandleFunc("/v1/reliability", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		if id == "" {
			fail(w, 401, "Sign in required")
			return
		}
		score, e := playerReliability(id)
		if e != nil {
			fail(w, 500, "Query failed")
			return
		}
		send(w, score)
	})
	m.HandleFunc("/v1/transition", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		role := roleOf(id)
		if r.Method != "POST" || (role != "organizer" && role != "admin") {
			fail(w, 403, "Organizer required")
			return
		}
		var b struct{ Match, State string }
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
		var state, owner string
		if tx.QueryRow("SELECT state,coalesce(organizer::text,'') FROM matches WHERE id::text=$1 FOR UPDATE", b.Match).Scan(&state, &owner) != nil || !canManageOwner(id, owner) {
			fail(w, 403, "Match unavailable")
			return
		}
		next := map[string]map[string]bool{"draft": {"open": true, "cancelled": true}, "open": {"closed": true, "cancelled": true}, "closed": {"assigned": true, "cancelled": true}, "assigned": {"payment_pending": true, "cancelled": true}, "payment_pending": {"confirmed": true, "cancelled": true}, "confirmed": {"in_progress": true, "cancelled": true}, "in_progress": {"completed": true}}
		if !next[state][b.State] {
			fail(w, 409, "Invalid state transition")
			return
		}
		if b.State == "assigned" || b.State == "confirmed" {
			var ready bool
			if tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM drafts WHERE match_id=m.id AND published)
			 AND (SELECT count(*) FROM registrations WHERE match_id=m.id AND status='confirmed' AND team IS NOT NULL)=14
			 AND ($2<>'confirmed' OR (
			  EXISTS(SELECT 1 FROM reservations WHERE match_id=m.id AND confirmed)
			  AND EXISTS(SELECT 1 FROM match_roles WHERE match_id=m.id AND kind='referee' AND accepted)
			  AND (EXISTS(SELECT 1 FROM match_roles WHERE match_id=m.id AND kind='kit' AND accepted)
			   OR EXISTS(SELECT 1 FROM equipment_handover WHERE match_id=m.id AND status='collected'))
			  AND NOT EXISTS(SELECT 1 FROM registrations WHERE match_id=m.id AND status='confirmed'
			   AND coalesce(charge,m.cost)>0 AND payment NOT IN ('paid','test_paid'))
			 )) FROM matches m WHERE id::text=$1`, b.Match, b.State).Scan(&ready) != nil || !ready {
				fail(w, 409, "Match prerequisites are incomplete")
				return
			}
		}
		if _, e = tx.Exec("UPDATE matches SET state=$1 WHERE id::text=$2", b.State, b.Match); e != nil {
			fail(w, 500, "Update failed")
			return
		}
		if _, e = tx.Exec("INSERT INTO notifications(user_id,message) SELECT user_id,$1 FROM registrations WHERE match_id::text=$2", "Match status changed to "+b.State, b.Match); e != nil {
			fail(w, 500, "Notification failed")
			return
		}
		if _, e = tx.Exec("INSERT INTO audit(actor,action,detail) VALUES($1,'match.transition',$2)", id, mustJSON(b)); e != nil || tx.Commit() != nil {
			fail(w, 500, "Commit failed")
			return
		}
		send(w, true)
	})
	m.HandleFunc("/v1/reserve", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		role := roleOf(id)
		if r.Method != "POST" || (role != "organizer" && role != "admin") {
			fail(w, 403, "Organizer required")
			return
		}
		var b struct{ Match, Pitch, Starts, Ends string }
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
		var pitch string
		if tx.QueryRow("SELECT id::text FROM pitches WHERE id::text=$1 FOR UPDATE", b.Pitch).Scan(&pitch) != nil {
			fail(w, 404, "Pitch unavailable")
			return
		}
		var owner string
		if tx.QueryRow("SELECT coalesce(organizer::text,'') FROM matches WHERE id::text=$1", b.Match).Scan(&owner) != nil || !canManageOwner(id, owner) {
			fail(w, 403, "Match unavailable")
			return
		}
		var count int
		if tx.QueryRow("SELECT count(*) FROM reservations WHERE pitch_id=$1 AND starts<$2::timestamptz AND ends>$3::timestamptz", pitch, b.Ends, b.Starts).Scan(&count) != nil || count > 0 {
			fail(w, 409, "Pitch time unavailable")
			return
		}
		if _, e = tx.Exec("INSERT INTO reservations(pitch_id,match_id,starts,ends) VALUES($1,$2,$3,$4)", pitch, b.Match, b.Starts, b.Ends); e != nil || tx.Commit() != nil {
			fail(w, 400, "Invalid reservation")
			return
		}
		send(w, true)
	})
}
