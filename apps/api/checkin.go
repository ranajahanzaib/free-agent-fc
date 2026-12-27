package main

import (
	"net/http"
	"os"
	"time"
)

func checkinRoutes(m *http.ServeMux) {
	m.HandleFunc("/v1/checkin-code", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		role := roleOf(id)
		if r.Method != "POST" || (role != "organizer" && role != "admin") {
			fail(w, 403, "Organizer required")
			return
		}
		var b struct{ Match string }
		if !body(r, &b) {
			fail(w, 400, "Invalid request")
			return
		}
		var start time.Time
		var minutes int
		if db.QueryRow("SELECT kickoff,minutes FROM matches WHERE id::text=$1 AND can_manage_owner($2,organizer::text) AND state NOT IN ('cancelled','completed')", b.Match, id).Scan(&start, &minutes) != nil {
			fail(w, 403, "Match unavailable")
			return
		}
		now := time.Now()
		end := start.Add(time.Duration(minutes) * time.Minute)
		if now.Before(start.Add(-30*time.Minute)) || now.After(end) {
			fail(w, 409, "Check-in opens 30 minutes before kickoff")
			return
		}
		t := token()
		if _, e := db.Exec("INSERT INTO checkin_tokens VALUES($1,$2,$3) ON CONFLICT(match_id) DO UPDATE SET token_hash=excluded.token_hash,expires=excluded.expires", b.Match, digest(t), end); e != nil {
			fail(w, 500, "Code creation failed")
			return
		}
		send(w, map[string]string{"url": os.Getenv("WEB_ORIGIN") + "/?checkin=" + t})
	})
	m.HandleFunc("/v1/checkin", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		if id == "" || r.Method != "POST" {
			fail(w, 401, "Sign in required")
			return
		}
		var b struct{ Token string }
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
		var match string
		if tx.QueryRow(`UPDATE registrations r SET attendance='attended' FROM checkin_tokens c JOIN matches m ON m.id=c.match_id
   WHERE r.match_id=c.match_id AND c.token_hash=$1 AND c.expires>now() AND m.state NOT IN ('cancelled','completed')
   AND r.user_id::text=$2 AND r.status='confirmed' AND r.attendance='unverified' RETURNING r.match_id::text`, digest(b.Token), id).Scan(&match) != nil {
			fail(w, 409, "Code expired or attendance already recorded")
			return
		}
		if _, e = tx.Exec("INSERT INTO audit(actor,action,detail) VALUES($1,'attendance.checkin',jsonb_build_object('match',$2::text))", id, match); e != nil || tx.Commit() != nil {
			fail(w, 500, "Check-in failed")
			return
		}
		send(w, true)
	})
}
