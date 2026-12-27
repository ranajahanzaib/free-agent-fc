package main

import "net/http"

func dashboardRoutes(m *http.ServeMux) {
	m.HandleFunc("/v1/operations-dashboard", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		role := roleOf(id)
		if role != "organizer" && role != "admin" {
			fail(w, 403, "Organizer required")
			return
		}
		rows(w, `SELECT m.id::text,m.title,m.kickoff,m.state,m.capacity,m.kickoff>now() AS upcoming,
   (SELECT count(*) FROM registrations r WHERE r.match_id=m.id AND r.status='confirmed') AS players,
   (SELECT count(*) FROM registrations r WHERE r.match_id=m.id AND r.status='confirmed' AND r.payment='unpaid') AS unpaid,
   (SELECT count(*) FROM match_roles a WHERE a.match_id=m.id AND a.kind='referee' AND a.accepted) AS referees,
   (SELECT count(*) FROM equipment_handover h WHERE h.match_id=m.id AND h.status IN ('collected','returned')) AS equipment,
   EXISTS(SELECT 1 FROM reservations p WHERE p.match_id=m.id AND p.confirmed) AS reserved,
   EXISTS(SELECT 1 FROM drafts d WHERE d.match_id=m.id AND d.published) AS published,
   (SELECT count(*) FROM registrations r WHERE r.match_id=m.id AND r.attendance='attended') AS attended,
   coalesce((SELECT sum(p.amount) FROM payments p WHERE p.match_id=m.id),0)::bigint AS received,
   coalesce((SELECT sum(f.amount) FROM refunds f JOIN payments p ON p.id=f.payment_id WHERE p.match_id=m.id AND f.status IN ('succeeded','submitted','pending')),0)::bigint AS refunded
   FROM matches m WHERE can_manage_owner($1,m.organizer::text)
   AND m.kickoff>now()-interval '30 days' ORDER BY m.kickoff`, id)
	})
}
