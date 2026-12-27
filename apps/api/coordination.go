package main

import (
	"net/http"
	"time"
)

func coordination(m *http.ServeMux) {
	m.HandleFunc("/v1/assign", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		role := roleOf(id)
		if r.Method != "POST" || (role != "organizer" && role != "admin") {
			fail(w, 403, "Organizer required")
			return
		}
		var b struct{ Match, User, Kind string }
		if !body(r, &b) || (b.Kind != "referee" && b.Kind != "kit") {
			fail(w, 400, "Invalid assignment")
			return
		}
		tx, e := db.Begin()
		if e != nil {
			fail(w, 500, "Transaction failed")
			return
		}
		defer tx.Rollback()
		var owner string
		var start time.Time
		var minutes int
		if tx.QueryRow("SELECT coalesce(organizer::text,''),kickoff,minutes FROM matches WHERE id::text=$1 FOR UPDATE", b.Match).Scan(&owner, &start, &minutes) != nil || !canManageOwner(id, owner) {
			fail(w, 403, "Match unavailable")
			return
		}
		var eligible bool
		if tx.QueryRow("SELECT CASE WHEN $2='referee' THEN p.referee ELSE p.kit END FROM profiles p JOIN users u ON u.id=p.user_id WHERE p.user_id::text=$1 AND u.verified", b.User, b.Kind).Scan(&eligible) != nil || !eligible {
			fail(w, 400, "Participant has not volunteered")
			return
		}
		if b.Kind == "referee" {
			var n int
			tx.QueryRow(`SELECT count(*) FROM matches m WHERE m.state<>'cancelled' AND m.kickoff<$3 AND m.kickoff+ m.minutes*interval '1 minute'>$2 AND (EXISTS(SELECT 1 FROM registrations r WHERE r.match_id=m.id AND r.user_id::text=$4 AND r.status='confirmed') OR (m.id::text<>$1 AND EXISTS(SELECT 1 FROM match_roles a WHERE a.match_id=m.id AND a.user_id::text=$4 AND a.kind='referee')))`, b.Match, start, start.Add(time.Duration(minutes)*time.Minute), b.User).Scan(&n)
			if n > 0 {
				fail(w, 409, "Referee has a match conflict")
				return
			}
		}
		if _, e = tx.Exec("INSERT INTO match_roles(match_id,kind,user_id) VALUES($1,$2,$3) ON CONFLICT(match_id,kind) DO UPDATE SET user_id=excluded.user_id,accepted=false", b.Match, b.Kind, b.User); e != nil {
			fail(w, 400, "Invalid assignment")
			return
		}
		if _, e = tx.Exec("INSERT INTO notifications(user_id,message) VALUES($1,$2)", b.User, "Please accept your "+b.Kind+" assignment"); e != nil || tx.Commit() != nil {
			fail(w, 500, "Assignment failed")
			return
		}
		send(w, true)
	})
	m.HandleFunc("/v1/accept-role", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		if id == "" || r.Method != "POST" {
			fail(w, 401, "Sign in required")
			return
		}
		var b struct{ Match, Kind string }
		if !body(r, &b) {
			fail(w, 400, "Invalid request")
			return
		}
		res, e := db.Exec("UPDATE match_roles SET accepted=true WHERE match_id::text=$1 AND kind=$2 AND user_id::text=$3", b.Match, b.Kind, id)
		if e != nil {
			fail(w, 400, "Invalid assignment")
			return
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			fail(w, 404, "Assignment unavailable")
			return
		}
		send(w, true)
	})
	m.HandleFunc("/v1/my-roles", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		if id == "" {
			fail(w, 401, "Sign in required")
			return
		}
		rows(w, "SELECT a.match_id::text AS match,a.kind,a.accepted,m.title FROM match_roles a JOIN matches m ON m.id=a.match_id WHERE a.user_id::text=$1", id)
	})
	m.HandleFunc("/v1/invite", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		role := roleOf(id)
		if r.Method != "POST" || (role != "organizer" && role != "admin") {
			fail(w, 403, "Organizer required")
			return
		}
		var b struct{ Match, User string }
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
		res, e := tx.Exec("INSERT INTO invitations(match_id,user_id,expires) SELECT id,$2::uuid,now()+interval '48 hours' FROM matches WHERE id::text=$1 AND can_manage_owner($3,organizer::text) AND state='open' ON CONFLICT DO NOTHING", b.Match, b.User, id)
		if e != nil {
			fail(w, 400, "Invalid invitation")
			return
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			fail(w, 409, "Invitation unavailable")
			return
		}
		if _, e = tx.Exec("INSERT INTO notifications(user_id,message) VALUES($1,'You have a match invitation')", b.User); e != nil || tx.Commit() != nil {
			fail(w, 500, "Invitation failed")
			return
		}
		send(w, true)
	})
	m.HandleFunc("/v1/invitations", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		if id == "" {
			fail(w, 401, "Sign in required")
			return
		}
		rows(w, "SELECT i.id::text,i.match_id::text AS match,m.title,i.status,i.expires FROM invitations i JOIN matches m ON m.id=i.match_id WHERE i.user_id::text=$1 AND i.expires>now() AND i.status='pending'", id)
	})
}
