package main

import (
	"net/http"
	"strings"
)

func disputeRoutes(m *http.ServeMux) {
	m.HandleFunc("/v1/attendance-disputes", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		if id == "" {
			fail(w, 401, "Sign in required")
			return
		}
		role := roleOf(id)
		if r.Method == "GET" {
			rows(w, `SELECT d.id::text,d.match_id::text AS match,d.user_id::text AS user,m.title,p.name,d.reason,d.status,d.resolution,
    r.attendance,d.created_at FROM attendance_disputes d JOIN matches m ON m.id=d.match_id
    JOIN registrations r ON r.match_id=d.match_id AND r.user_id=d.user_id
    LEFT JOIN profiles p ON p.user_id=d.user_id
    WHERE d.user_id::text=$1 OR ($2 IN ('organizer','admin') AND can_manage_owner($1,m.organizer::text))
    ORDER BY d.created_at DESC`, id, role)
			return
		}
		var b struct{ Action, Match, Dispute, Reason, Status string }
		if r.Method != "POST" || !body(r, &b) || len(strings.TrimSpace(b.Reason)) < 3 || len(b.Reason) > 1000 {
			fail(w, 400, "A reason is required")
			return
		}
		tx, e := db.Begin()
		if e != nil {
			fail(w, 500, "Transaction failed")
			return
		}
		defer tx.Rollback()
		switch b.Action {
		case "open":
			var owner string
			if tx.QueryRow(`SELECT coalesce(m.organizer::text,'') FROM registrations r JOIN matches m ON m.id=r.match_id
    WHERE r.match_id::text=$1 AND r.user_id::text=$2 AND r.status='confirmed' AND m.state<>'cancelled'
    AND m.kickoff<now() AND r.attendance IN ('attended','late','excused','late_cancel','no_show') FOR UPDATE OF r`, b.Match, id).Scan(&owner) != nil {
				fail(w, 409, "Attendance cannot be disputed")
				return
			}
			if _, e = tx.Exec("INSERT INTO attendance_disputes(match_id,user_id,reason) VALUES($1,$2,$3)", b.Match, id, b.Reason); e != nil {
				fail(w, 409, "A dispute is already open")
				return
			}
			if _, e = tx.Exec("INSERT INTO notifications(user_id,message) VALUES($1,'Attendance dispute requires review')", owner); e != nil {
				fail(w, 500, "Notification failed")
				return
			}
		case "resolve":
			if role != "organizer" && role != "admin" {
				fail(w, 403, "Organizer required")
				return
			}
			allowed := map[string]bool{"attended": true, "late": true, "excused": true, "late_cancel": true, "no_show": true, "unverified": true, "dismissed": true}
			if !allowed[b.Status] {
				fail(w, 400, "Invalid resolution")
				return
			}
			var match, user, owner string
			if tx.QueryRow(`SELECT d.match_id::text,d.user_id::text,coalesce(m.organizer::text,'') FROM attendance_disputes d
    JOIN matches m ON m.id=d.match_id WHERE d.id::text=$1 AND d.status='open' FOR UPDATE OF d`, b.Dispute).Scan(&match, &user, &owner) != nil || !canManageOwner(id, owner) {
				fail(w, 403, "Dispute unavailable")
				return
			}
			outcome := "resolved"
			if b.Status == "dismissed" {
				outcome = "dismissed"
			} else if _, e = tx.Exec("UPDATE registrations SET attendance=$1 WHERE match_id=$2 AND user_id=$3", b.Status, match, user); e != nil {
				fail(w, 500, "Correction failed")
				return
			}
			if _, e = tx.Exec("UPDATE attendance_disputes SET status=$1,resolution=$2,resolved_by=$3,resolved_at=now() WHERE id::text=$4", outcome, b.Reason, id, b.Dispute); e != nil {
				fail(w, 500, "Resolution failed")
				return
			}
			if _, e = tx.Exec("INSERT INTO notifications(user_id,message) VALUES($1,'Attendance dispute reviewed')", user); e != nil {
				fail(w, 500, "Notification failed")
				return
			}
		default:
			fail(w, 400, "Unknown action")
			return
		}
		if _, e = tx.Exec("INSERT INTO audit(actor,action,detail) VALUES($1,$2,$3)", id, "attendance.dispute."+b.Action, mustJSON(b)); e != nil || tx.Commit() != nil {
			fail(w, 500, "Commit failed")
			return
		}
		send(w, true)
	})
	m.HandleFunc("/v1/attendance-history", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		if id == "" {
			fail(w, 401, "Sign in required")
			return
		}
		rows(w, `SELECT r.match_id::text AS match,m.title,m.kickoff,r.attendance,
   EXISTS(SELECT 1 FROM attendance_disputes d WHERE d.match_id=r.match_id AND d.user_id=r.user_id AND d.status='open') AS disputed
   FROM registrations r JOIN matches m ON m.id=r.match_id WHERE r.user_id::text=$1 AND r.status='confirmed'
   AND m.kickoff<now() AND m.state<>'cancelled' ORDER BY m.kickoff DESC`, id)
	})
}
