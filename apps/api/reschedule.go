package main

import (
	"net/http"
	"time"
)

func rescheduleRoutes(m *http.ServeMux) {
	m.HandleFunc("/v1/reschedule", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		role := roleOf(id)
		if r.Method != "POST" || (role != "organizer" && role != "admin") {
			fail(w, 403, "Organizer required")
			return
		}
		var b struct{ Match, Pitch, Starts string }
		if !body(r, &b) {
			fail(w, 400, "Invalid request")
			return
		}
		start, e := time.Parse(time.RFC3339, b.Starts)
		if e != nil || !start.After(time.Now()) {
			fail(w, 400, "A future kickoff is required")
			return
		}
		tx, e := db.Begin()
		if e != nil {
			fail(w, 500, "Transaction failed")
			return
		}
		defer tx.Rollback()
		var owner, state string
		var minutes int
		if tx.QueryRow("SELECT coalesce(organizer::text,''),state,minutes FROM matches WHERE id::text=$1 FOR UPDATE", b.Match).Scan(&owner, &state, &minutes) != nil || !canManageOwner(id, owner) {
			fail(w, 403, "Match unavailable")
			return
		}
		if state != "open" && state != "closed" && state != "assigned" && state != "payment_pending" && state != "confirmed" {
			fail(w, 409, "Match cannot be rescheduled")
			return
		}
		var pitch string
		if tx.QueryRow("SELECT id::text FROM pitches WHERE id::text=$1 FOR UPDATE", b.Pitch).Scan(&pitch) != nil {
			fail(w, 404, "Pitch unavailable")
			return
		}
		end := start.Add(time.Duration(minutes) * time.Minute)
		var conflicts int
		if tx.QueryRow(`SELECT count(*) FROM registrations WHERE match_id::text=$1 AND status='confirmed'
		 AND NOT player_available_at(user_id,$2,$3,$4)`, b.Match, start, end, cityZone()).Scan(&conflicts) != nil || conflicts > 0 {
			fail(w, 409, "A confirmed player has conflicting availability")
			return
		}
		if tx.QueryRow(`SELECT count(*) FROM reservations WHERE pitch_id=$1 AND match_id::text<>$2 AND starts<$3 AND ends>$4`, pitch, b.Match, end, start).Scan(&conflicts) != nil || conflicts > 0 {
			fail(w, 409, "Pitch has a booking conflict")
			return
		}
		if tx.QueryRow(`SELECT count(*) FROM matches m WHERE m.id::text<>$1 AND m.state<>'cancelled' AND m.kickoff<$3 AND m.kickoff+m.minutes*interval '1 minute'>$2
   AND (m.pitch_id=$4 OR EXISTS(SELECT 1 FROM match_roles a JOIN match_roles b ON a.user_id=b.user_id
    WHERE a.match_id=m.id AND b.match_id::text=$1 AND a.kind='referee' AND b.kind='referee')
    OR EXISTS(SELECT 1 FROM registrations a JOIN registrations b ON a.user_id=b.user_id
    WHERE a.match_id=m.id AND b.match_id::text=$1 AND a.status='confirmed' AND b.status='confirmed'))`, b.Match, start, end, pitch).Scan(&conflicts) != nil || conflicts > 0 {
			fail(w, 409, "Match has a scheduling conflict")
			return
		}
		if _, e = tx.Exec("UPDATE matches SET pitch_id=$1,kickoff=$2,registration_deadline=CASE WHEN registration_deadline IS NULL THEN NULL ELSE least(registration_deadline,$2::timestamptz) END WHERE id::text=$3", pitch, start, b.Match); e != nil {
			fail(w, 500, "Update failed")
			return
		}
		if _, e = tx.Exec("UPDATE reservations SET pitch_id=$1,starts=$2,ends=$3 WHERE match_id::text=$4", pitch, start, end, b.Match); e != nil {
			fail(w, 409, "Reservation update failed")
			return
		}
		if _, e = tx.Exec("INSERT INTO notifications(user_id,message) SELECT user_id,'Match venue or kickoff changed' FROM registrations WHERE match_id::text=$1 AND status IN ('confirmed','pending','waitlisted')", b.Match); e != nil {
			fail(w, 500, "Notification failed")
			return
		}
		if _, e = tx.Exec("INSERT INTO audit(actor,action,detail) VALUES($1,'match.rescheduled',$2)", id, mustJSON(b)); e != nil || tx.Commit() != nil {
			fail(w, 500, "Commit failed")
			return
		}
		send(w, true)
	})
}
