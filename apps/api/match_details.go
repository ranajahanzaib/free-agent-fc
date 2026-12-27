package main

import (
	"encoding/json"
	"net/http"
)

func matchDetailRoutes(m *http.ServeMux) {
	m.HandleFunc("/v1/match-details", func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("match")
		var detail, breakdown string
		e := db.QueryRow(`SELECT jsonb_build_object('minimum',m.minimum_players,'formation',m.formation,
   'paymentDeadline',coalesce(m.payment_deadline,m.kickoff),'reliabilityReviewBelow',m.reliability_review_below,
   'positions',coalesce((SELECT jsonb_object_agg(pos,greatest(0,needed-filled)) FROM
    (SELECT f.pos,count(*)*2 needed,(SELECT count(*) FROM registrations r JOIN profiles p ON p.user_id=r.user_id
      WHERE r.match_id=m.id AND r.status='confirmed' AND coalesce(r.position,p.positions[1])=f.pos) filled
     FROM unnest(m.formation) f(pos) GROUP BY f.pos) s),'{}'::jsonb))::text,
   coalesce((SELECT (to_jsonb(c)-'match_id')::text FROM cost_breakdowns c WHERE c.match_id=m.id),'null')
   FROM matches m WHERE m.id::text=$1 AND m.state<>'cancelled'`, id).Scan(&detail, &breakdown)
		if e != nil {
			fail(w, 404, "Match unavailable")
			return
		}
		send(w, map[string]any{"details": json.RawMessage(detail), "breakdown": json.RawMessage(breakdown)})
	})
}
