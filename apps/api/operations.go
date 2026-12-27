package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

func roleOf(id string) string {
	var role string
	db.QueryRow("SELECT role FROM users WHERE id::text=$1", id).Scan(&role)
	return role
}
func operations(m *http.ServeMux) {
	m.HandleFunc("/v1/profile", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		if id == "" {
			fail(w, 401, "Sign in required")
			return
		}
		if r.Method != "POST" {
			fail(w, 405, "Method not allowed")
			return
		}
		var b struct {
			Name, City, Area, Availability, Experience, PreferredTimes string
			Positions, SecondaryPositions                              []string
			Skill                                                      int
			Keeper, Referee, Kit                                       bool
			AvailableForGames                                          bool
		}
		if !body(r, &b) || b.Name == "" || b.City == "" || b.Skill < 1 || b.Skill > 5 {
			fail(w, 400, "Invalid profile")
			return
		}
		for _, p := range append(b.Positions, b.SecondaryPositions...) {
			if p != "GK" && p != "DEF" && p != "MID" && p != "FWD" {
				fail(w, 400, "Invalid position")
				return
			}
		}
		if b.Positions == nil {
			b.Positions = []string{}
		}
		if b.SecondaryPositions == nil {
			b.SecondaryPositions = []string{}
		}
		j, _ := json.Marshal(b.Positions)
		secondary, _ := json.Marshal(b.SecondaryPositions)
		_, e := db.Exec(`UPDATE profiles SET name=$1,city=$2,area=$3,availability=$4,positions=ARRAY(SELECT jsonb_array_elements_text($5::jsonb)),skill=$6,keeper=$7,referee=$8,kit=$9,secondary_positions=ARRAY(SELECT jsonb_array_elements_text($11::jsonb)),experience=$12,preferred_times=$13,available_for_games=$14 WHERE user_id=$10`, b.Name, b.City, b.Area, b.Availability, string(j), b.Skill, b.Keeper, b.Referee, b.Kit, id, string(secondary), b.Experience, b.PreferredTimes, b.AvailableForGames)
		if e != nil {
			fail(w, 500, "Profile update failed")
			return
		}
		send(w, true)
	})
	m.HandleFunc("/v1/attendance", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		role := roleOf(id)
		if r.Method != "POST" || (role != "organizer" && role != "admin") {
			fail(w, 403, "Organizer required")
			return
		}
		var b struct{ Match, User, Status string }
		if !body(r, &b) {
			fail(w, 400, "Invalid request")
			return
		}
		allowed := map[string]bool{"attended": true, "late": true, "excused": true, "late_cancel": true, "no_show": true, "disputed": true, "unverified": true}
		if !allowed[b.Status] {
			fail(w, 400, "Invalid status")
			return
		}
		tx, e := db.Begin()
		if e != nil {
			fail(w, 500, "Transaction failed")
			return
		}
		defer tx.Rollback()
		res, e := tx.Exec(`UPDATE registrations SET attendance=$1 WHERE match_id::text=$2 AND user_id::text=$3 AND status='confirmed' AND EXISTS(SELECT 1 FROM matches WHERE id=registrations.match_id AND can_manage_owner($4,organizer::text))`, b.Status, b.Match, b.User, id)
		if e != nil {
			fail(w, 400, "Update failed")
			return
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			fail(w, 404, "Registration unavailable")
			return
		}
		_, e = tx.Exec("INSERT INTO audit(actor,action,detail) VALUES($1,'attendance.updated',$2)", id, mustJSON(b))
		if e != nil || tx.Commit() != nil {
			fail(w, 500, "Audit failed")
			return
		}
		send(w, true)
	})
	m.HandleFunc("/v1/league", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		role := roleOf(id)
		if role != "admin" {
			fail(w, 403, "League administrator required")
			return
		}
		if r.Method == "GET" {
			rows(w, "SELECT id::text,name,starts FROM leagues WHERE owner::text=$1", id)
			return
		}
		var b struct {
			Name, Starts, Action, League string
			Double                       bool
		}
		if r.Method != "POST" || !body(r, &b) {
			fail(w, 400, "Invalid request")
			return
		}
		switch b.Action {
		case "create":
			var lid string
			if strings.TrimSpace(b.Name) == "" || db.QueryRow("INSERT INTO leagues(name,owner,starts) VALUES($1,$2,$3) RETURNING id::text", b.Name, id, b.Starts).Scan(&lid) != nil {
				fail(w, 400, "Invalid league")
				return
			}
			send(w, map[string]string{"id": lid})
		default:
			fail(w, 400, "Unknown action")
		}
	})
}
func mustJSON(v any) string { b, _ := json.Marshal(v); return string(b) }
