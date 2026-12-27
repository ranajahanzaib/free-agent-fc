package main

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"os"
	"strings"
	"time"
)

func readModels(m *http.ServeMux) {
	m.HandleFunc("/v1/capabilities", func(w http.ResponseWriter, r *http.Request) {
		send(w, map[string]bool{"demoPayments": os.Getenv("DEMO_MODE") == "true", "stripe": os.Getenv("STRIPE_SECRET_KEY") != ""})
	})
	m.HandleFunc("/v1/my-teams", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		if id == "" {
			fail(w, 401, "Sign in required")
			return
		}
		rows(w, `SELECT m.id::text,m.title,r.team,r.position,p.name FROM registrations mine JOIN matches m ON m.id=mine.match_id JOIN registrations r ON r.match_id=mine.match_id AND r.team=mine.team JOIN profiles p ON p.user_id=r.user_id WHERE mine.user_id::text=$1 AND mine.team IS NOT NULL AND r.status='confirmed' ORDER BY m.kickoff,r.team,p.name`, id)
	})

	m.HandleFunc("/v1/roster", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		role := roleOf(id)
		if role != "organizer" && role != "admin" {
			fail(w, 403, "Organizer required")
			return
		}
		rows(w, `SELECT r.match_id::text AS match,r.user_id::text AS id,p.name,r.attendance,r.payment FROM registrations r JOIN profiles p ON p.user_id=r.user_id JOIN matches m ON m.id=r.match_id WHERE r.status='confirmed' AND can_manage_owner($1,m.organizer::text) ORDER BY m.kickoff,p.name`, id)
	})
	m.HandleFunc("/v1/demo-pay", func(w http.ResponseWriter, r *http.Request) {
		if os.Getenv("DEMO_MODE") != "true" || r.Method != "POST" {
			fail(w, 404, "Unavailable")
			return
		}
		id := uid(r)
		if id == "" {
			fail(w, 401, "Sign in required")
			return
		}
		var b struct{ Match string }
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
		var amount int64
		if tx.QueryRow(`UPDATE registrations r SET payment='test_paid' FROM matches m WHERE r.match_id=m.id AND r.user_id::text=$1
         AND r.match_id::text=$2 AND r.status='confirmed' AND r.payment='unpaid'
         AND m.state IN ('open','closed','assigned','payment_pending') AND coalesce(m.payment_deadline,m.kickoff)>now() RETURNING coalesce(r.charge,m.cost)`, id, b.Match).Scan(&amount) != nil {
			fail(w, 409, "No payable registration")
			return
		}
		if _, e = tx.Exec("INSERT INTO payments(match_id,user_id,amount,test_simulated) VALUES($1,$2,$3,true)", b.Match, id, amount); e != nil || tx.Commit() != nil {
			fail(w, 500, "Payment failed")
			return
		}
		send(w, true)
	})

	m.HandleFunc("/v1/profile-data", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		if id == "" {
			fail(w, 401, "Sign in required")
			return
		}
		rows(w, "SELECT name,city,area,availability,array_to_json(positions)::text AS positions,array_to_json(secondary_positions)::text AS secondary_positions,experience,preferred_times,skill,keeper,referee,kit,available_for_games FROM profiles WHERE user_id::text=$1", id)
	})
	m.HandleFunc("/v1/finance", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		if id == "" {
			fail(w, 401, "Sign in required")
			return
		}
		rows(w, "SELECT m.title,coalesce(r.charge,m.cost) AS cost,r.payment,m.kickoff,m.id::text AS match FROM registrations r JOIN matches m ON m.id=r.match_id WHERE r.user_id::text=$1 ORDER BY m.kickoff", id)
	})
	m.HandleFunc("/v1/league-data", func(w http.ResponseWriter, r *http.Request) {
		rows(w, "SELECT l.id::text,l.name,l.starts,(SELECT count(*) FROM league_teams t WHERE t.league_id=l.id) AS teams,(SELECT count(*) FROM fixtures f WHERE f.league_id=l.id) AS fixtures FROM leagues l ORDER BY starts")
	})
	m.HandleFunc("/v1/verify", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			fail(w, 405, "Method not allowed")
			return
		}
		var b struct{ Token string }
		if !body(r, &b) {
			fail(w, 400, "Invalid token")
			return
		}
		res, e := db.Exec("UPDATE users SET verified=true,token=NULL WHERE token=$1 AND token_kind='verify' AND token_expires>now()", digest(b.Token))
		if e != nil {
			fail(w, 500, "Verification failed")
			return
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			fail(w, 400, "Invalid or expired token")
			return
		}
		send(w, true)
	})
	m.HandleFunc("/v1/recover", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			fail(w, 405, "Method not allowed")
			return
		}
		var b struct{ Email string }
		if !body(r, &b) {
			fail(w, 400, "Invalid request")
			return
		}
		t := token()
		var id string
		if db.QueryRow("UPDATE users SET token=$1,token_kind='reset',token_expires=now()+interval '1 hour' WHERE email=$2 RETURNING id::text", digest(t), strings.ToLower(b.Email)).Scan(&id) == nil {
			db.Exec("INSERT INTO jobs(kind,payload) VALUES('recovery',jsonb_build_object('user',$1::text,'token',$2::text))", id, t)
		}
		send(w, true)
	})
	m.HandleFunc("/v1/reset", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			fail(w, 405, "Method not allowed")
			return
		}
		var b struct{ Token, Password string }
		if !body(r, &b) || len(b.Password) < 12 {
			fail(w, 400, "Invalid request")
			return
		}
		resetPassword(w, b.Token, b.Password)
	})
}
func digest(s string) string { v := sha256.Sum256([]byte(s)); return hex.EncodeToString(v[:]) }

var _ = time.Now
