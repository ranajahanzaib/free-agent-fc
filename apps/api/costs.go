package main

import (
	"freeagentfc/internal/billing"
	"net/http"
)

func costRoutes(m *http.ServeMux) {
	m.HandleFunc("/v1/costs", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		role := roleOf(id)
		if r.Method != "POST" || (role != "organizer" && role != "admin") {
			fail(w, 403, "Organizer required")
			return
		}
		var b struct {
			Match                                             string
			Pitch, Referee, Equipment, Discount, Subsidy, Fee int64
			Players                                           int
		}
		if !body(r, &b) || b.Pitch < 0 || b.Referee < 0 || b.Equipment < 0 || b.Discount < 0 || b.Subsidy < 0 || b.Fee < 0 || b.Pitch > 100000000 || b.Referee > 100000000 || b.Equipment > 100000000 || b.Fee > 100000000 || b.Players < 1 || b.Players > 100 {
			fail(w, 400, "Invalid breakdown")
			return
		}
		total := b.Pitch + b.Referee + b.Equipment + b.Fee - b.Discount - b.Subsidy
		shares, e := billing.Split(total, b.Players)
		if e != nil {
			fail(w, 400, "Discounts exceed total")
			return
		}
		tx, e := db.Begin()
		if e != nil {
			fail(w, 500, "Transaction failed")
			return
		}
		defer tx.Rollback()
		var owner string
		if tx.QueryRow("SELECT coalesce(organizer::text,'') FROM matches WHERE id::text=$1 FOR UPDATE", b.Match).Scan(&owner) != nil || !canManageOwner(id, owner) {
			fail(w, 403, "Match unavailable")
			return
		}
		var n int
		tx.QueryRow("SELECT count(*) FROM registrations WHERE match_id::text=$1", b.Match).Scan(&n)
		if n > 0 {
			fail(w, 409, "Existing commitments prevent price changes")
			return
		}
		if _, e = tx.Exec("INSERT INTO cost_breakdowns VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9) ON CONFLICT(match_id) DO UPDATE SET pitch=excluded.pitch,referee=excluded.referee,equipment=excluded.equipment,discount=excluded.discount,subsidy=excluded.subsidy,fee=excluded.fee,players=excluded.players,shares=excluded.shares", b.Match, b.Pitch, b.Referee, b.Equipment, b.Discount, b.Subsidy, b.Fee, b.Players, mustJSON(shares)); e != nil {
			fail(w, 400, "Invalid breakdown")
			return
		}
		// Fixed charge rounds up to the nearest minor unit. Any excess is at most one unit per player.
		if _, e = tx.Exec("UPDATE matches SET cost=$1 WHERE id::text=$2", shares[0], b.Match); e != nil || tx.Commit() != nil {
			fail(w, 500, "Save failed")
			return
		}
		send(w, map[string]any{"total": total, "shares": shares})
	})
}
