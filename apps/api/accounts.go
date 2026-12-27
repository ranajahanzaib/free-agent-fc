package main

import (
	"encoding/json"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

func accountRoutes(m *http.ServeMux) {
	m.HandleFunc("/v1/account-export", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		if id == "" || r.Method != "GET" {
			fail(w, 401, "Sign in required")
			return
		}
		var email string
		if db.QueryRow("SELECT email FROM users WHERE id::text=$1", id).Scan(&email) != nil {
			fail(w, 404, "Account unavailable")
			return
		}
		var profile, history, notes string
		db.QueryRow("SELECT row_to_json(p)::text FROM profiles p WHERE user_id::text=$1", id).Scan(&profile)
		db.QueryRow("SELECT coalesce(json_agg(r),'[]'::json)::text FROM registrations r WHERE user_id::text=$1", id).Scan(&history)
		db.QueryRow("SELECT coalesce(json_agg(n),'[]'::json)::text FROM notifications n WHERE user_id::text=$1", id).Scan(&notes)
		send(w, map[string]any{"email": email, "profile": json.RawMessage(profile), "registrations": json.RawMessage(history), "notifications": json.RawMessage(notes)})
	})
	m.HandleFunc("/v1/account-delete", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		if id == "" || r.Method != "POST" {
			fail(w, 401, "Sign in required")
			return
		}
		var b struct{ Password string }
		if !body(r, &b) {
			fail(w, 400, "Password required")
			return
		}
		var hash string
		if db.QueryRow("SELECT password FROM users WHERE id::text=$1", id).Scan(&hash) != nil || !checkPassword(hash, b.Password) {
			fail(w, 403, "Invalid password")
			return
		}
		tx, e := db.Begin()
		if e != nil {
			fail(w, 500, "Transaction failed")
			return
		}
		defer tx.Rollback()
		for _, q := range []string{"DELETE FROM sessions WHERE user_id=$1", "DELETE FROM profiles WHERE user_id=$1", "DELETE FROM notifications WHERE user_id=$1", "DELETE FROM role_requests WHERE user_id=$1", "DELETE FROM invitations WHERE user_id=$1", "DELETE FROM match_roles WHERE user_id=$1"} {
			if _, e = tx.Exec(q, id); e != nil {
				fail(w, 500, "Deletion failed")
				return
			}
		}
		if _, e = tx.Exec("UPDATE users SET email=$1,password='disabled',role='deleted',verified=false,token=NULL,token_kind=NULL,token_expires=NULL WHERE id=$2", id+"@deleted.invalid", id); e != nil {
			fail(w, 500, "Deletion failed")
			return
		}
		if _, e = tx.Exec("INSERT INTO audit(actor,action) VALUES($1,'account.deleted')", id); e != nil || tx.Commit() != nil {
			fail(w, 500, "Deletion failed")
			return
		}
		http.SetCookie(w, &http.Cookie{Name: "session", Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode})
		send(w, true)
	})
	m.HandleFunc("/v1/role-request", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		if id == "" {
			fail(w, 401, "Sign in required")
			return
		}
		if r.Method == "GET" {
			if roleOf(id) == "admin" {
				rows(w, "SELECT r.user_id::text AS id,p.name,r.status FROM role_requests r JOIN profiles p ON p.user_id=r.user_id WHERE r.status='pending' ORDER BY r.created_at")
				return
			}
			rows(w, "SELECT status FROM role_requests WHERE user_id::text=$1", id)
			return
		}
		if r.Method != "POST" {
			fail(w, 405, "Method not allowed")
			return
		}
		var b struct{ User, Action string }
		if !body(r, &b) {
			fail(w, 400, "Invalid request")
			return
		}
		if b.Action == "request" {
			if roleOf(id) != "player" {
				fail(w, 409, "Account already has workspace access")
				return
			}
			_, e := db.Exec("INSERT INTO role_requests(user_id) VALUES($1) ON CONFLICT(user_id) DO UPDATE SET status='pending'", id)
			if e != nil {
				fail(w, 500, "Request failed")
				return
			}
			send(w, true)
			return
		}
		if roleOf(id) != "admin" || (b.Action != "approve" && b.Action != "reject") {
			fail(w, 403, "Administrator required")
			return
		}
		tx, e := db.Begin()
		if e != nil {
			fail(w, 500, "Transaction failed")
			return
		}
		defer tx.Rollback()
		status := "rejected"
		if b.Action == "approve" {
			status = "approved"
		}
		res, e := tx.Exec("UPDATE role_requests SET status=$1 WHERE user_id::text=$2 AND status='pending'", status, b.User)
		if e != nil {
			fail(w, 500, "Update failed")
			return
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			fail(w, 404, "Request unavailable")
			return
		}
		if status == "approved" {
			res, err := tx.Exec("UPDATE users SET role='organizer' WHERE id::text=$1 AND role='player' AND verified", b.User)
			if err != nil {
				fail(w, 500, "Role update failed")
				return
			}
			n, _ := res.RowsAffected()
			if n == 0 {
				fail(w, 409, "Account must be verified before approval")
				return
			}
		}
		if _, e = tx.Exec("INSERT INTO notifications(user_id,message) VALUES($1,$2)", b.User, "Organizer request "+status); e != nil {
			fail(w, 500, "Notification failed")
			return
		}
		if _, e = tx.Exec("INSERT INTO audit(actor,action,detail) VALUES($1,'role.review',$2)", id, mustJSON(b)); e != nil || tx.Commit() != nil {
			fail(w, 500, "Commit failed")
			return
		}
		send(w, true)
	})
}
func checkPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}
