package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/smtp"
	"os"
	"path/filepath"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	db, e := sql.Open("pgx", os.Getenv("DATABASE_URL"))
	if e != nil {
		log.Fatal(e)
	}
	defer db.Close()
	for {
		if _, e = db.Exec(`INSERT INTO notifications(user_id,message,event_key)
       SELECT r.user_id,'Match reminder: '||m.title,'reminder:'||m.id::text
       FROM registrations r JOIN matches m ON m.id=r.match_id
       WHERE r.status='confirmed' AND m.state IN ('open','closed','assigned','payment_pending','confirmed')
       AND m.kickoff>now() AND m.kickoff<=now()+interval '24 hours'
       ON CONFLICT DO NOTHING`); e != nil {
			log.Print(e)
		}
		if _, e = db.Exec(`INSERT INTO notifications(user_id,message,event_key)
		 SELECT r.user_id,'Payment deadline: '||m.title,'payment-due:'||m.id::text
		 FROM registrations r JOIN matches m ON m.id=r.match_id
		 WHERE r.status='confirmed' AND r.payment='unpaid' AND coalesce(r.charge,m.cost)>0
		 AND m.state IN ('open','closed','assigned','payment_pending')
		 AND coalesce(m.payment_deadline,m.kickoff)>now()
		 AND coalesce(m.payment_deadline,m.kickoff)<=now()+interval '24 hours'
		 ON CONFLICT DO NOTHING`); e != nil {
			log.Print(e)
		}
		if e = process(db); e != nil {
			log.Print(e)
		}
		time.Sleep(time.Second * 3)
	}
}
func process(db *sql.DB) error {
	tx, e := db.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	var id, kind string
	var payload []byte
	e = tx.QueryRow("SELECT id::text,kind,payload FROM jobs WHERE available<=now() ORDER BY CASE WHEN kind IN ('verify','recovery') THEN 0 ELSE 1 END,available FOR UPDATE SKIP LOCKED LIMIT 1").Scan(&id, &kind, &payload)
	if e == sql.ErrNoRows {
		return nil
	}
	if e != nil {
		return e
	}
	var p struct{ User, Token, Message string }
	if json.Unmarshal(payload, &p) != nil {
		return fmt.Errorf("invalid job")
	}
	var email string
	if e = tx.QueryRow("SELECT email FROM users WHERE id::text=$1", p.User).Scan(&email); e != nil {
		_, e = tx.Exec("DELETE FROM jobs WHERE id=$1", id)
		if e != nil {
			return e
		}
		return tx.Commit()
	}
	origin := os.Getenv("WEB_ORIGIN")
	msg := fmt.Sprintf("To: %s\r\nSubject: Free Agent FC %s\r\n\r\n%s/?%s=%s\r\n", email, kind, origin, kind, p.Token)
	if kind == "notification" {
		msg = fmt.Sprintf("To: %s\r\nSubject: Free Agent FC notification\r\n\r\n%s\r\n%s/\r\n", email, p.Message, origin)
	}
	if host := os.Getenv("SMTP_ADDR"); host != "" {
		var auth smtp.Auth
		if user := os.Getenv("SMTP_USER"); user != "" {
			server := host
			for i, c := range host {
				if c == ':' {
					server = host[:i]
					break
				}
			}
			auth = smtp.PlainAuth("", user, os.Getenv("SMTP_PASSWORD"), server)
		}
		e = smtp.SendMail(host, auth, os.Getenv("SMTP_FROM"), []string{email}, []byte(msg))
	} else {
		dir := os.Getenv("EMAIL_PREVIEW_DIR")
		if dir == "" {
			dir = "/tmp/freeagent-email"
		}
		e = os.MkdirAll(dir, 0700)
		if e == nil {
			e = os.WriteFile(filepath.Join(dir, id+".eml"), []byte(msg), 0600)
		}
	}
	if e != nil {
		_, err := tx.Exec("UPDATE jobs SET attempts=attempts+1,available=now()+interval '1 minute' WHERE id=$1", id)
		if err != nil {
			return err
		}
		return tx.Commit()
	}
	_, e = tx.Exec("DELETE FROM jobs WHERE id=$1", id)
	if e != nil {
		return e
	}
	return tx.Commit()
}
