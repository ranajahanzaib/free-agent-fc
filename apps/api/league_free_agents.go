package main

import "net/http"

func leagueFreeAgentRoutes(m *http.ServeMux) {
	m.HandleFunc("/v1/league-free-agents", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		if id == "" {
			fail(w, 401, "Sign in required")
			return
		}
		division := r.URL.Query().Get("division")
		if r.Method == "GET" {
			rows(w, `SELECT a.user_id::text AS user,p.name,a.status,a.team_id::text AS team FROM league_free_agent_requests a
    JOIN divisions d ON d.id=a.division_id JOIN leagues l ON l.id=d.league_id
    LEFT JOIN profiles p ON p.user_id=a.user_id WHERE d.id::text=$1 AND
    (a.user_id::text=$2 OR ($3='admin' AND can_manage_owner($2,l.owner::text))) ORDER BY a.created_at`, division, id, roleOf(id))
			return
		}
		var b struct{ Division, Action, User string }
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
		var owner string
		if tx.QueryRow("SELECT l.owner::text FROM divisions d JOIN leagues l ON l.id=d.league_id WHERE d.id::text=$1 AND d.ends>=current_date FOR UPDATE OF d", b.Division).Scan(&owner) != nil {
			fail(w, 404, "Division unavailable")
			return
		}
		switch b.Action {
		case "apply":
			var verified bool
			if tx.QueryRow("SELECT verified FROM users WHERE id::text=$1", id).Scan(&verified) != nil || !verified {
				fail(w, 403, "Verify your email first")
				return
			}
			var n int
			if tx.QueryRow("SELECT count(*) FROM team_roster r JOIN league_teams t ON t.id=r.team_id WHERE t.division_id::text=$1 AND r.user_id::text=$2", b.Division, id).Scan(&n) != nil || n > 0 {
				fail(w, 409, "Already rostered")
				return
			}
			res, e := tx.Exec(`INSERT INTO league_free_agent_requests(division_id,user_id) VALUES($1,$2)
    ON CONFLICT(division_id,user_id) DO UPDATE SET status='pending',team_id=NULL,created_at=now()
    WHERE league_free_agent_requests.status IN ('withdrawn','rejected')`, b.Division, id)
			if e != nil {
				fail(w, 400, "Application failed")
				return
			}
			if n, _ := res.RowsAffected(); n == 0 {
				fail(w, 409, "Application already exists")
				return
			}
			if _, e = tx.Exec("INSERT INTO notifications(user_id,message) VALUES($1,'League free-agent application received')", owner); e != nil {
				fail(w, 500, "Notification failed")
				return
			}
		case "withdraw":
			res, e := tx.Exec("UPDATE league_free_agent_requests SET status='withdrawn' WHERE division_id::text=$1 AND user_id::text=$2 AND status='pending'", b.Division, id)
			if e != nil {
				fail(w, 500, "Withdrawal failed")
				return
			}
			if n, _ := res.RowsAffected(); n == 0 {
				fail(w, 409, "Application unavailable")
				return
			}
		case "reject":
			if roleOf(id) != "admin" || !canManageOwner(id, owner) {
				fail(w, 403, "League administrator required")
				return
			}
			res, e := tx.Exec("UPDATE league_free_agent_requests SET status='rejected' WHERE division_id::text=$1 AND user_id::text=$2 AND status='pending'", b.Division, b.User)
			if e != nil {
				fail(w, 500, "Review failed")
				return
			}
			if n, _ := res.RowsAffected(); n == 0 {
				fail(w, 409, "Application unavailable")
				return
			}
			if _, e = tx.Exec("INSERT INTO notifications(user_id,message) VALUES($1,'League free-agent application reviewed')", b.User); e != nil {
				fail(w, 500, "Notification failed")
				return
			}
		default:
			fail(w, 400, "Unknown action")
			return
		}
		if tx.Commit() != nil {
			fail(w, 500, "Commit failed")
			return
		}
		send(w, true)
	})
}
