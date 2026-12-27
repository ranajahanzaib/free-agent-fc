package main

import (
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

func resetPassword(w http.ResponseWriter, t, p string) {
	hash, e := bcrypt.GenerateFromPassword([]byte(p), bcrypt.DefaultCost)
	if e != nil {
		fail(w, 400, "Invalid password")
		return
	}
	tx, e := db.Begin()
	if e != nil {
		fail(w, 500, "Transaction failed")
		return
	}
	defer tx.Rollback()
	var id string
	if tx.QueryRow("UPDATE users SET password=$1,token=NULL WHERE token=$2 AND token_kind='reset' AND token_expires>now() RETURNING id::text", string(hash), digest(t)).Scan(&id) != nil {
		fail(w, 400, "Invalid token")
		return
	}
	if _, e = tx.Exec("DELETE FROM sessions WHERE user_id=$1", id); e != nil || tx.Commit() != nil {
		fail(w, 500, "Reset failed")
		return
	}
	send(w, true)
}
