package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"
)

func equipmentRoutes(m *http.ServeMux) {
	m.HandleFunc("/v1/equipment", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		role := roleOf(id)
		if id == "" {
			fail(w, 401, "Sign in required")
			return
		}
		if r.Method == "GET" {
			rows(w, `SELECT e.id::text,e.name,e.condition,h.id::text AS handover,h.status,h.match_id::text AS match,h.holder::text
    FROM equipment e LEFT JOIN equipment_handover h ON h.equipment_id=e.id
    LEFT JOIN organizations o ON o.id=e.organization_id
    WHERE ($2 IN ('organizer','admin') AND can_manage_owner($1,o.owner::text)) OR h.holder::text=$1 ORDER BY e.name,h.updated_at DESC`, id, role)
			return
		}
		if r.Method != "POST" || (role != "organizer" && role != "admin") {
			fail(w, 403, "Organizer required")
			return
		}
		var b struct{ Action, Name, Item, Match, Holder, Organization string }
		if !body(r, &b) {
			fail(w, 400, "Invalid request")
			return
		}
		switch b.Action {
		case "create":
			if strings.TrimSpace(b.Name) == "" {
				fail(w, 400, "Equipment name required")
				return
			}
			var item string
			if db.QueryRow(`INSERT INTO equipment(name,organization_id)
			 SELECT $1,id FROM organizations WHERE (id::text=$2 OR ($2='' AND owner::text=$3))
			 AND can_manage_owner($3,owner::text) RETURNING id::text`, b.Name, b.Organization, id).Scan(&item) != nil {
				fail(w, 500, "Create failed")
				return
			}
			send(w, map[string]string{"id": item})
		case "assign":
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
			var eligible bool
			if tx.QueryRow("SELECT kit FROM profiles WHERE user_id::text=$1", b.Holder).Scan(&eligible) != nil || !eligible {
				fail(w, 400, "Holder has not volunteered")
				return
			}
			var item string
			if tx.QueryRow(`SELECT e.id::text FROM equipment e JOIN organizations o ON o.id=e.organization_id
			 WHERE e.id::text=$1 AND o.owner::text=$2 FOR UPDATE OF e`, b.Item, owner).Scan(&item) != nil {
				fail(w, 404, "Item unavailable")
				return
			}
			var busy int
			tx.QueryRow(`SELECT count(*) FROM equipment_handover h JOIN matches m ON m.id=h.match_id JOIN matches target ON target.id::text=$2
    WHERE h.equipment_id=$1 AND h.status NOT IN ('returned','missing') AND m.state<>'cancelled'
    AND m.kickoff<target.kickoff+target.minutes*interval '1 minute' AND m.kickoff+m.minutes*interval '1 minute'>target.kickoff`, item, b.Match).Scan(&busy)
			if busy > 0 {
				fail(w, 409, "Equipment already assigned at that time")
				return
			}
			if _, e = tx.Exec("INSERT INTO equipment_handover(equipment_id,match_id,holder) VALUES($1,$2,$3)", item, b.Match, b.Holder); e != nil {
				fail(w, 409, "Assignment unavailable")
				return
			}
			if _, e = tx.Exec("INSERT INTO notifications(user_id,message) VALUES($1,'Equipment handover requested')", b.Holder); e != nil || tx.Commit() != nil {
				fail(w, 500, "Assignment failed")
				return
			}
			send(w, true)
		default:
			fail(w, 400, "Unknown action")
		}
	})
	m.HandleFunc("/v1/handover", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		if id == "" || r.Method != "POST" {
			fail(w, 401, "Sign in required")
			return
		}
		var b struct{ Handover, Status string }
		if !body(r, &b) {
			fail(w, 400, "Invalid request")
			return
		}
		res, e := db.Exec(`UPDATE equipment_handover SET status=$1,updated_at=now() WHERE id::text=$2 AND holder::text=$3
   AND ((status='requested' AND $1='collected') OR (status='collected' AND $1 IN ('returned','missing')))`, b.Status, b.Handover, id)
		if e != nil {
			fail(w, 500, "Update failed")
			return
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			fail(w, 409, "Invalid handover transition")
			return
		}
		send(w, true)
	})
	m.HandleFunc("/v1/notification-preferences", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		if id == "" {
			fail(w, 401, "Sign in required")
			return
		}
		if r.Method == "GET" {
			email := true
			raw := "{}"
			err := db.QueryRow("SELECT email,categories::text FROM notification_preferences WHERE user_id::text=$1", id).Scan(&email, &raw)
			if err != nil && err != sql.ErrNoRows {
				fail(w, 500, "Preferences unavailable")
				return
			}
			categories := map[string]bool{}
			if json.Unmarshal([]byte(raw), &categories) != nil {
				fail(w, 500, "Invalid preferences")
				return
			}
			send(w, map[string]any{"email": email, "categories": categories})
			return
		}
		var b struct {
			Email      bool
			Categories map[string]bool
		}
		if r.Method != "POST" || !body(r, &b) {
			fail(w, 400, "Invalid request")
			return
		}
		for k := range b.Categories {
			switch k {
			case "matches", "payments", "teams", "coordination", "reminders", "attendance", "fixtures":
			default:
				fail(w, 400, "Unknown notification category")
				return
			}
		}
		if b.Categories == nil {
			b.Categories = map[string]bool{}
		}
		if _, e := db.Exec("INSERT INTO notification_preferences(user_id,email,categories) VALUES($1,$2,$3) ON CONFLICT(user_id) DO UPDATE SET email=excluded.email,categories=excluded.categories", id, b.Email, mustJSON(b.Categories)); e != nil {
			fail(w, 500, "Update failed")
			return
		}
		send(w, true)
	})
	m.HandleFunc("/v1/match-readiness", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		role := roleOf(id)
		if role != "organizer" && role != "admin" {
			fail(w, 403, "Organizer required")
			return
		}
		var players, paid, refs, kits, items int
		e := db.QueryRow(`SELECT
   (SELECT count(*) FROM registrations WHERE match_id=m.id AND status='confirmed'),
   (SELECT count(*) FROM registrations WHERE match_id=m.id AND status='confirmed' AND payment IN ('paid','test_paid')),
   (SELECT count(*) FROM match_roles WHERE match_id=m.id AND kind='referee' AND accepted),
   (SELECT count(*) FROM match_roles WHERE match_id=m.id AND kind='kit' AND accepted),
   (SELECT count(*) FROM equipment_handover WHERE match_id=m.id AND status IN ('collected','returned'))
   FROM matches m WHERE m.id::text=$1 AND can_manage_owner($2,m.organizer::text)`, r.URL.Query().Get("match"), id).Scan(&players, &paid, &refs, &kits, &items)
		if e != nil {
			fail(w, 404, "Match unavailable")
			return
		}
		send(w, map[string]int{"players": players, "paid": paid, "referees": refs, "holders": kits, "equipment": items})
	})
}
