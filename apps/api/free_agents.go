package main

import "net/http"

func freeAgentRoutes(m *http.ServeMux) {
	m.HandleFunc("/v1/free-agents", func(w http.ResponseWriter, r *http.Request) {
		if uid(r) == "" {
			fail(w, 401, "Sign in required")
			return
		}
		rows(w, `SELECT p.user_id::text,p.name,p.city,p.skill,p.availability,
   array_to_json(p.positions)::text AS positions,coalesce(s.samples,0) AS samples,
   CASE WHEN s.samples>=5 THEN round(100*s.good/nullif(s.weight,0))::int END AS reliability
   FROM profiles p LEFT JOIN LATERAL (
    SELECT count(*) AS samples,sum(weight) AS weight,sum(weight*value) AS good FROM (
     SELECT 1/(1+extract(epoch FROM (now()-m.kickoff))/7776000) AS weight,
      CASE r.attendance WHEN 'attended' THEN 1 WHEN 'late' THEN 0.75 ELSE 0 END AS value
     FROM registrations r JOIN matches m ON m.id=r.match_id WHERE r.user_id=p.user_id
      AND r.status='confirmed' AND m.kickoff<now() AND m.state<>'cancelled'
      AND r.attendance IN ('attended','late','late_cancel','no_show')
      AND NOT EXISTS(SELECT 1 FROM attendance_disputes d WHERE d.match_id=r.match_id AND d.user_id=r.user_id AND d.status='open')
    ) a
   ) s ON true WHERE p.available_for_games AND ($1='' OR p.city ILIKE '%'||$1||'%')
    AND ($2='' OR $2=ANY(p.positions) OR $2=ANY(p.secondary_positions)) ORDER BY p.name LIMIT 250`,
			r.URL.Query().Get("city"), r.URL.Query().Get("position"))
	})
}
