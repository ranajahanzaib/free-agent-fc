package main

import (
	"database/sql"
	"net/http"
	"strings"
)

func squadRoutes(m *http.ServeMux) {
	m.HandleFunc("/v1/squads", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		if id == "" {
			fail(w, 401, "Sign in required")
			return
		}
		if r.Method == "GET" {
			rows(w, `SELECT s.id::text,s.name,s.captain::text,sm.status,
    (SELECT count(*) FROM squad_members x WHERE x.squad_id=s.id AND x.status='accepted') AS members
    FROM squads s JOIN squad_members sm ON sm.squad_id=s.id WHERE sm.user_id::text=$1 ORDER BY s.created_at DESC`, id)
			return
		}
		var b struct{ Action, Name, Squad, User, Match string }
		if r.Method != "POST" || !body(r, &b) {
			fail(w, 400, "Invalid request")
			return
		}
		tx, e := db.Begin()
		if e != nil {
			fail(w, 500, "Transaction failed")
			return
		}
		defer tx.Rollback()
		switch b.Action {
		case "create":
			if strings.TrimSpace(b.Name) == "" {
				fail(w, 400, "Squad name required")
				return
			}
			if tx.QueryRow("INSERT INTO squads(name,captain) VALUES($1,$2) RETURNING id::text", b.Name, id).Scan(&b.Squad) != nil {
				fail(w, 500, "Create failed")
				return
			}
			if _, e = tx.Exec("INSERT INTO squad_members VALUES($1,$2,'accepted')", b.Squad, id); e != nil {
				fail(w, 500, "Membership failed")
				return
			}
		case "invite":
			var captain string
			if tx.QueryRow("SELECT captain::text FROM squads WHERE id::text=$1 FOR UPDATE", b.Squad).Scan(&captain) != nil || captain != id {
				fail(w, 403, "Captain required")
				return
			}
			var n int
			tx.QueryRow("SELECT count(*) FROM squad_members WHERE squad_id=$1 AND status IN ('accepted','invited')", b.Squad).Scan(&n)
			if n >= 7 {
				fail(w, 409, "Squad is full")
				return
			}
			var available bool
			if tx.QueryRow("SELECT p.available_for_games FROM profiles p JOIN users u ON u.id=p.user_id WHERE p.user_id::text=$1 AND u.verified", b.User).Scan(&available) != nil || !available {
				fail(w, 409, "Player is not accepting invitations")
				return
			}
			if _, e = tx.Exec("INSERT INTO squad_members VALUES($1,$2,'invited')", b.Squad, b.User); e != nil {
				fail(w, 409, "Invite unavailable")
				return
			}
			if _, e = tx.Exec("INSERT INTO notifications(user_id,message) VALUES($1,'You have a squad invitation')", b.User); e != nil {
				fail(w, 500, "Notification failed")
				return
			}
		case "accept", "decline":
			status := "accepted"
			if b.Action == "decline" {
				status = "declined"
			}
			res, err := tx.Exec("UPDATE squad_members SET status=$1 WHERE squad_id::text=$2 AND user_id::text=$3 AND status='invited'", status, b.Squad, id)
			if err != nil {
				fail(w, 400, "Invalid invitation")
				return
			}
			n, _ := res.RowsAffected()
			if n == 0 {
				fail(w, 404, "Invitation unavailable")
				return
			}
		case "register":
			var captain, state string
			var cap int
			if tx.QueryRow("SELECT captain::text FROM squads WHERE id::text=$1 FOR UPDATE", b.Squad).Scan(&captain) != nil || captain != id {
				fail(w, 403, "Captain required")
				return
			}
			var approval bool
			if tx.QueryRow("SELECT state,capacity,approval_required FROM matches WHERE id::text=$1 AND coalesce(registration_deadline,kickoff)>now() AND kickoff>now() FOR UPDATE", b.Match).Scan(&state, &cap, &approval) != nil || state != "open" {
				fail(w, 409, "Match unavailable")
				return
			}
			var members []string
			rs, err := tx.Query(`SELECT s.user_id::text FROM squad_members s JOIN users u ON u.id=s.user_id WHERE s.squad_id::text=$1 AND s.status='accepted' AND u.verified ORDER BY s.user_id`, b.Squad)
			if err != nil {
				fail(w, 500, "Roster unavailable")
				return
			}
			for rs.Next() {
				var u string
				rs.Scan(&u)
				members = append(members, u)
			}
			rs.Close()
			var count int
			tx.QueryRow("SELECT count(*) FROM registrations WHERE match_id=$1 AND status='confirmed'", b.Match).Scan(&count)
			if len(members) == 0 || count+len(members) > cap {
				fail(w, 409, "Insufficient squad places")
				return
			}
			var cost int64
			tx.QueryRow("SELECT cost FROM matches WHERE id=$1", b.Match).Scan(&cost)
			status := "confirmed"
			if approval {
				status = "pending"
			}
			var threshold sql.NullInt64
			if tx.QueryRow("SELECT reliability_review_below FROM matches WHERE id=$1", b.Match).Scan(&threshold) != nil {
				fail(w, 500, "Eligibility lookup failed")
				return
			}
			for i, u := range members {
				memberStatus := status
				if threshold.Valid && memberStatus == "confirmed" {
					score, e := playerReliability(u)
					if e != nil {
						fail(w, 500, "Eligibility lookup failed")
						return
					}
					if score.Established && score.Percent < float64(threshold.Int64) {
						memberStatus = "pending"
					}
				}
				var available bool
				if tx.QueryRow("SELECT player_available_at($1::uuid,kickoff,kickoff+minutes*interval '1 minute',$3) FROM matches WHERE id::text=$2", u, b.Match, cityZone()).Scan(&available) != nil || !available {
					fail(w, 409, "A squad member has conflicting availability")
					return
				}
				charge := cost
				var share sql.NullInt64
				tx.QueryRow("SELECT (shares->>$2::int)::bigint FROM cost_breakdowns WHERE match_id=$1", b.Match, count+i).Scan(&share)
				if share.Valid {
					charge = share.Int64
				}
				if _, e = tx.Exec("INSERT INTO registrations(match_id,user_id,status,charge) VALUES($1,$2,$3,$4)", b.Match, u, memberStatus, charge); e != nil {
					fail(w, 409, "A squad member is already registered")
					return
				}
				if _, e = tx.Exec("INSERT INTO notifications(user_id,message) VALUES($1,$2)", u, "Squad registration: "+memberStatus); e != nil {
					fail(w, 500, "Notification failed")
					return
				}
			}
		default:
			fail(w, 400, "Unknown action")
			return
		}
		if tx.Commit() != nil {
			fail(w, 500, "Commit failed")
			return
		}
		send(w, map[string]string{"id": b.Squad})
	})
	m.HandleFunc("/v1/squad-members", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		if id == "" {
			fail(w, 401, "Sign in required")
			return
		}
		rows(w, `SELECT p.name,s.status,s.user_id::text AS id FROM squad_members s JOIN profiles p ON p.user_id=s.user_id
    WHERE s.squad_id::text=$1 AND EXISTS(SELECT 1 FROM squad_members me WHERE me.squad_id=s.squad_id AND me.user_id::text=$2 AND me.status='accepted')`, r.URL.Query().Get("squad"), id)
	})
}
