package main

import "net/http"

func resultRoutes(m *http.ServeMux) {
	m.HandleFunc("/v1/match-result", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			rows(w, `SELECT x.home_score,x.away_score,x.updated_at FROM match_results x JOIN matches m ON m.id=x.match_id
    WHERE m.id::text=$1 AND m.state<>'cancelled'`, r.URL.Query().Get("match"))
			return
		}
		id := uid(r)
		role := roleOf(id)
		if r.Method != "POST" || (role != "organizer" && role != "admin") {
			fail(w, 403, "Organizer required")
			return
		}
		var b struct {
			Match      string
			Home, Away int
		}
		if !body(r, &b) || b.Home < 0 || b.Away < 0 || b.Home > 99 || b.Away > 99 {
			fail(w, 400, "Invalid score")
			return
		}
		tx, e := db.Begin()
		if e != nil {
			fail(w, 500, "Transaction failed")
			return
		}
		defer tx.Rollback()
		res, e := tx.Exec(`INSERT INTO match_results(match_id,home_score,away_score,recorded_by)
   SELECT id,$1,$2,$3::uuid FROM matches WHERE id::text=$4 AND state IN ('in_progress','completed')
   AND can_manage_owner($3::text,organizer::text)
   ON CONFLICT(match_id) DO UPDATE SET home_score=excluded.home_score,away_score=excluded.away_score,
   recorded_by=excluded.recorded_by,updated_at=now()`, b.Home, b.Away, id, b.Match)
		if e != nil {
			fail(w, 400, "Result unavailable")
			return
		}
		if n, _ := res.RowsAffected(); n == 0 {
			fail(w, 403, "Match unavailable")
			return
		}
		if _, e = tx.Exec("INSERT INTO audit(actor,action,detail) VALUES($1,'match.result',$2)", id, mustJSON(b)); e != nil || tx.Commit() != nil {
			fail(w, 500, "Commit failed")
			return
		}
		send(w, true)
	})
}
