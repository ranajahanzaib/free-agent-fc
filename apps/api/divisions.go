package main

import (
	"database/sql"
	"encoding/json"
	"freeagentfc/internal/scheduling"
	"net/http"
	"strings"
)

type divisionReadiness struct {
	Teams       int      `json:"teams"`
	Players     int      `json:"players"`
	Slots       int      `json:"slots"`
	Refereed    int      `json:"refereed"`
	Coverage    int      `json:"coverage"`
	Substitutes int      `json:"substitutes"`
	Reliable    int      `json:"reliable"`
	Blockers    []string `json:"blockers"`
}

func readiness(tx *sql.Tx, division string, double bool) (divisionReadiness, error) {
	v := divisionReadiness{Blockers: []string{}}
	err := tx.QueryRow(`SELECT count(*) FROM league_teams WHERE division_id=$1 AND confirmed`, division).Scan(&v.Teams)
	if err != nil {
		return v, err
	}
	if err = tx.QueryRow(`SELECT count(DISTINCT r.user_id) FROM team_roster r JOIN league_teams t ON t.id=r.team_id WHERE t.division_id=$1 AND t.confirmed`, division).Scan(&v.Players); err != nil {
		return v, err
	}
	if err = tx.QueryRow(`SELECT count(*),count(referee_id) FROM division_slots s WHERE division_id=$1 AND NOT EXISTS(SELECT 1 FROM division_blackouts b WHERE b.division_id=s.division_id AND b.day=s.starts::date)`, division).Scan(&v.Slots, &v.Refereed); err != nil {
		return v, err
	}
	if v.Teams < 2 {
		v.Blockers = append(v.Blockers, "At least two confirmed teams are required")
	}
	var incomplete int
	if err = tx.QueryRow(`SELECT count(*) FROM league_teams t WHERE t.division_id=$1 AND t.confirmed AND (SELECT count(*) FROM team_roster r WHERE r.team_id=t.id)<7`, division).Scan(&incomplete); err != nil {
		return v, err
	}
	if incomplete > 0 {
		v.Blockers = append(v.Blockers, "Every confirmed team needs seven rostered players")
	}
	if err = tx.QueryRow(`SELECT count(DISTINCT t.id) FROM league_teams t JOIN team_roster r ON r.team_id=t.id
	 JOIN profiles p ON p.user_id=r.user_id WHERE t.division_id=$1 AND t.confirmed
	 AND (p.keeper OR 'GK'=ANY(p.positions) OR 'GK'=ANY(p.secondary_positions))`, division).Scan(&v.Coverage); err != nil {
		return v, err
	}
	if err = tx.QueryRow(`SELECT coalesce(sum(greatest(n-7,0)),0) FROM
	 (SELECT count(r.user_id) n FROM league_teams t LEFT JOIN team_roster r ON r.team_id=t.id
	 WHERE t.division_id=$1 AND t.confirmed GROUP BY t.id) a`, division).Scan(&v.Substitutes); err != nil {
		return v, err
	}
	if err = tx.QueryRow(`SELECT count(DISTINCT tr.user_id) FROM team_roster tr JOIN league_teams t ON t.id=tr.team_id
	 WHERE t.division_id=$1 AND t.confirmed AND EXISTS(SELECT 1 FROM registrations r WHERE r.user_id=tr.user_id AND r.attendance='attended')`, division).Scan(&v.Reliable); err != nil {
		return v, err
	}
	if v.Coverage < v.Teams {
		v.Blockers = append(v.Blockers, "Every confirmed team needs goalkeeper coverage")
	}
	games := v.Teams * (v.Teams - 1) / 2
	if double {
		games *= 2
	}
	if v.Slots < games {
		v.Blockers = append(v.Blockers, "Insufficient venue slots for the round robin")
	}
	if v.Refereed < games {
		v.Blockers = append(v.Blockers, "Insufficient referee coverage")
	}
	return v, nil
}
func divisionRoutes(m *http.ServeMux) {
	m.HandleFunc("/v1/divisions", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		role := roleOf(id)
		if r.Method == "GET" {
			rows(w, `SELECT d.id::text,d.name,d.starts,d.ends,d.double_round,l.name AS league FROM divisions d JOIN leagues l ON l.id=d.league_id ORDER BY d.starts`)
			return
		}
		if r.Method != "POST" || role != "admin" {
			fail(w, 403, "League administrator required")
			return
		}
		var b struct {
			Action, League, Division, Name, Starts, Ends, Team, User, Pitch, Referee, Day, Fixture, Slot string
			Double, Confirmed                                                                            bool
			Home, Away                                                                                   int
			Win, Draw, Loss                                                                              int
			TieBreakers                                                                                  []string
		}
		if !body(r, &b) {
			fail(w, 400, "Invalid request")
			return
		}
		if b.Action == "create" {
			var d string
			if strings.TrimSpace(b.Name) == "" || db.QueryRow(`INSERT INTO divisions(league_id,name,starts,ends,double_round) SELECT id,$1,$2::date,$3::date,$4 FROM leagues WHERE id::text=$5 AND can_manage_owner($6,owner::text) RETURNING id::text`, b.Name, b.Starts, b.Ends, b.Double, b.League, id).Scan(&d) != nil {
				fail(w, 400, "Invalid division or league")
				return
			}
			send(w, map[string]string{"id": d})
			return
		}
		tx, e := db.Begin()
		if e != nil {
			fail(w, 500, "Transaction failed")
			return
		}
		defer tx.Rollback()
		var d string
		var double bool
		if tx.QueryRow(`SELECT d.id::text,d.double_round FROM divisions d JOIN leagues l ON l.id=d.league_id WHERE d.id::text=$1 AND can_manage_owner($2,l.owner::text) FOR UPDATE OF d`, b.Division, id).Scan(&d, &double) != nil {
			fail(w, 403, "Division unavailable")
			return
		}
		switch b.Action {
		case "configure":
			if b.Win < 0 || b.Draw < 0 || b.Loss < 0 || b.Win > 100 || b.Draw > 100 || b.Loss > 100 || len(b.TieBreakers) != 3 {
				fail(w, 400, "Invalid scoring rules")
				return
			}
			seen := map[string]bool{}
			for _, rule := range b.TieBreakers {
				if (rule != "difference" && rule != "for" && rule != "head_to_head") || seen[rule] {
					fail(w, 400, "Invalid tie breakers")
					return
				}
				seen[rule] = true
			}
			if _, e = tx.Exec("UPDATE divisions SET win_points=$1,draw_points=$2,loss_points=$3,tie_breakers=ARRAY(SELECT jsonb_array_elements_text($4::jsonb)) WHERE id=$5", b.Win, b.Draw, b.Loss, mustJSON(b.TieBreakers), d); e != nil {
				fail(w, 500, "Scoring update failed")
				return
			}
		case "readiness":
			v, e := readiness(tx, d, double)
			if e != nil {
				fail(w, 500, "Readiness failed")
				return
			}
			send(w, v)
			return
		case "team":
			if strings.TrimSpace(b.Name) == "" {
				fail(w, 400, "Team name required")
				return
			}
			var team string
			e = tx.QueryRow("INSERT INTO league_teams(league_id,division_id,name,confirmed) SELECT league_id,id,$2,$3 FROM divisions WHERE id=$1 RETURNING id::text", d, b.Name, b.Confirmed).Scan(&team)
			if e != nil {
				fail(w, 400, "Team could not be added")
				return
			}
			if tx.Commit() != nil {
				fail(w, 500, "Commit failed")
				return
			}
			send(w, map[string]string{"id": team})
			return
		case "roster":
			var exists int
			if tx.QueryRow("SELECT count(*) FROM team_roster r JOIN league_teams t ON t.id=r.team_id WHERE t.division_id=$1 AND r.user_id::text=$2", d, b.User).Scan(&exists) != nil || exists > 0 {
				fail(w, 409, "Player already rostered")
				return
			}
			res, err := tx.Exec(`INSERT INTO team_roster(team_id,user_id) SELECT id,$2::uuid FROM league_teams WHERE id::text=$1 AND division_id=$3 ON CONFLICT DO NOTHING`, b.Team, b.User, d)
			if err != nil {
				fail(w, 400, "Invalid roster")
				return
			}
			n, _ := res.RowsAffected()
			if n == 0 {
				fail(w, 409, "Team unavailable or player already rostered")
				return
			}
			res, err = tx.Exec("UPDATE league_free_agent_requests SET status='assigned',team_id=$1 WHERE division_id=$2 AND user_id::text=$3 AND status='pending'", b.Team, d, b.User)
			if err != nil {
				fail(w, 500, "Application update failed")
				return
			}
			if n, _ = res.RowsAffected(); n > 0 {
				if _, err = tx.Exec("INSERT INTO notifications(user_id,message) VALUES($1,'League team assignment confirmed')", b.User); err != nil {
					fail(w, 500, "Notification failed")
					return
				}
			}
		case "slot":
			if b.Referee != "" {
				var eligible bool
				if tx.QueryRow("SELECT referee FROM profiles WHERE user_id::text=$1", b.Referee).Scan(&eligible) != nil || !eligible {
					fail(w, 400, "Referee has not volunteered")
					return
				}
			}
			var ref any
			if b.Referee != "" {
				ref = b.Referee
			}
			if _, e = tx.Exec("INSERT INTO division_slots(division_id,pitch_id,starts,ends,referee_id) VALUES($1,$2,$3,$4,$5)", d, b.Pitch, b.Starts, b.Ends, ref); e != nil {
				fail(w, 400, "Invalid slot")
				return
			}
		case "blackout":
			if _, e = tx.Exec("INSERT INTO division_blackouts VALUES($1,$2) ON CONFLICT DO NOTHING", d, b.Day); e != nil {
				fail(w, 400, "Invalid date")
				return
			}
		case "move":
			if _, e = tx.Exec("SELECT pg_advisory_xact_lock(741923)"); e != nil {
				fail(w, 500, "Schedule lock failed")
				return
			}
			var home, away string
			if tx.QueryRow("SELECT home::text,away::text FROM fixtures WHERE id::text=$1 AND division_id=$2 AND published AND home_score IS NULL AND away_score IS NULL FOR UPDATE", b.Fixture, d).Scan(&home, &away) != nil {
				fail(w, 409, "Only unplayed fixtures can be moved")
				return
			}
			var conflicts int
			err := tx.QueryRow(`SELECT count(*) FROM division_slots s JOIN divisions d ON d.id=s.division_id
			 WHERE s.id::text=$1 AND s.division_id=$2 AND s.starts::date BETWEEN d.starts AND d.ends
			 AND s.referee_id IS NOT NULL AND NOT EXISTS(SELECT 1 FROM division_blackouts b WHERE b.division_id=d.id AND b.day=s.starts::date)
			 AND NOT EXISTS(SELECT 1 FROM reservations r WHERE r.pitch_id=s.pitch_id AND r.starts<s.ends AND r.ends>s.starts)
			 AND NOT EXISTS(SELECT 1 FROM fixtures f JOIN division_slots o ON o.id=f.slot_id
			  WHERE f.id::text<>$3 AND o.starts<s.ends AND o.ends>s.starts AND
			  (o.pitch_id=s.pitch_id OR o.referee_id=s.referee_id OR f.home::text IN ($4,$5) OR f.away::text IN ($4,$5)))`,
				b.Slot, d, b.Fixture, home, away).Scan(&conflicts)
			if err != nil || conflicts != 1 {
				fail(w, 409, "Slot unavailable or conflicts with another booking")
				return
			}
			if _, e = tx.Exec("UPDATE fixtures SET slot_id=(SELECT id FROM division_slots WHERE id::text=$1) WHERE id::text=$2", b.Slot, b.Fixture); e != nil {
				fail(w, 409, "Fixture could not be moved")
				return
			}
			if _, e = tx.Exec(`INSERT INTO notifications(user_id,message) SELECT DISTINCT user_id,'League fixture rescheduled'
			 FROM team_roster WHERE team_id::text IN ($1,$2)`, home, away); e != nil {
				fail(w, 500, "Notification failed")
				return
			}
		case "generate":
			v, err := readiness(tx, d, double)
			if err != nil {
				fail(w, 500, "Readiness failed")
				return
			}
			if len(v.Blockers) > 0 {
				w.WriteHeader(409)
				send(w, v)
				return
			}
			var existing int
			tx.QueryRow("SELECT count(*) FROM fixtures WHERE division_id=$1", d).Scan(&existing)
			if existing > 0 {
				fail(w, 409, "Fixtures already published")
				return
			}
			rs, err := tx.Query("SELECT id::text FROM league_teams WHERE division_id=$1 AND confirmed ORDER BY name,id", d)
			if err != nil {
				fail(w, 500, "Team query failed")
				return
			}
			var teams []string
			for rs.Next() {
				var t string
				rs.Scan(&t)
				teams = append(teams, t)
			}
			rs.Close()
			pairs := scheduling.RoundRobin(teams, double)
			// Serialize fixture generation across divisions sharing venues or referees.
			if _, e = tx.Exec("SELECT pg_advisory_xact_lock(741923)"); e != nil {
				fail(w, 500, "Schedule lock failed")
				return
			}
			rs, err = tx.Query(`SELECT s.id::text,s.pitch_id::text,coalesce(s.referee_id::text,''),s.starts,s.ends FROM division_slots s
            JOIN divisions d ON d.id=s.division_id WHERE s.division_id=$1 AND s.starts::date BETWEEN d.starts AND d.ends
            AND NOT EXISTS(SELECT 1 FROM division_blackouts b WHERE b.division_id=s.division_id AND b.day=s.starts::date)
            ORDER BY s.starts,s.id`, d)
			if err != nil {
				fail(w, 500, "Slot query failed")
				return
			}
			var slots []scheduling.Slot
			for rs.Next() {
				var slot scheduling.Slot
				if rs.Scan(&slot.ID, &slot.Pitch, &slot.Referee, &slot.Start, &slot.End) != nil {
					rs.Close()
					fail(w, 500, "Slot read failed")
					return
				}
				slots = append(slots, slot)
			}
			rs.Close()
			rs, err = tx.Query(`SELECT s.id::text,s.pitch_id::text,coalesce(s.referee_id::text,''),s.starts,s.ends FROM fixtures f JOIN division_slots s ON s.id=f.slot_id
             UNION ALL SELECT id::text,pitch_id::text,'',starts,ends FROM reservations`)
			if err != nil {
				fail(w, 500, "Conflict query failed")
				return
			}
			var occupied []scheduling.Slot
			for rs.Next() {
				var slot scheduling.Slot
				if rs.Scan(&slot.ID, &slot.Pitch, &slot.Referee, &slot.Start, &slot.End) != nil {
					rs.Close()
					fail(w, 500, "Conflict read failed")
					return
				}
				occupied = append(occupied, slot)
			}
			rs.Close()
			bookings, err := scheduling.AssignSlots(pairs, slots, occupied)
			if err != nil {
				fail(w, 409, err.Error())
				return
			}
			for _, booking := range bookings {
				p := booking.Pair
				if _, e = tx.Exec(`INSERT INTO fixtures(league_id,division_id,home,away,round,slot_id,published)
              SELECT league_id,id,$2,$3,$4,$5,true FROM divisions WHERE id=$1`, d, p.Home, p.Away, p.Round, booking.Slot.ID); e != nil {
					fail(w, 409, "Fixture conflict")
					return
				}
			}
			if _, e = tx.Exec(`INSERT INTO notifications(user_id,message) SELECT DISTINCT r.user_id,'League fixtures published' FROM team_roster r JOIN league_teams t ON t.id=r.team_id WHERE t.division_id=$1`, d); e != nil {
				fail(w, 500, "Notification failed")
				return
			}
		case "result":
			if b.Home < 0 || b.Away < 0 || b.Home > 99 || b.Away > 99 {
				fail(w, 400, "Invalid score")
				return
			}
			res, err := tx.Exec("UPDATE fixtures SET home_score=$1,away_score=$2 WHERE id::text=$3 AND division_id=$4 AND published", b.Home, b.Away, b.Fixture, d)
			if err != nil {
				fail(w, 400, "Invalid result")
				return
			}
			n, _ := res.RowsAffected()
			if n == 0 {
				fail(w, 404, "Fixture unavailable")
				return
			}
		default:
			fail(w, 400, "Unknown action")
			return
		}
		if _, e = tx.Exec("INSERT INTO audit(actor,action,detail) VALUES($1,$2,$3)", id, "division."+b.Action, mustJSON(b)); e != nil || tx.Commit() != nil {
			fail(w, 500, "Commit failed")
			return
		}
		send(w, true)
	})
	m.HandleFunc("/v1/division-slots", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		if roleOf(id) != "admin" {
			fail(w, 403, "League administrator required")
			return
		}
		rows(w, `SELECT s.id::text,s.starts,s.ends,p.name AS pitch FROM division_slots s
		 JOIN divisions d ON d.id=s.division_id JOIN leagues l ON l.id=d.league_id JOIN pitches p ON p.id=s.pitch_id
		 WHERE d.id::text=$1 AND can_manage_owner($2,l.owner::text) ORDER BY s.starts`, r.URL.Query().Get("division"), id)
	})
	m.HandleFunc("/v1/division-detail", func(w http.ResponseWriter, r *http.Request) {
		d := r.URL.Query().Get("division")
		var points scheduling.Points
		var rulesJSON string
		if db.QueryRow("SELECT win_points,draw_points,loss_points,array_to_json(tie_breakers)::text FROM divisions WHERE id::text=$1", d).Scan(&points.Win, &points.Draw, &points.Loss, &rulesJSON) != nil {
			fail(w, 404, "Division unavailable")
			return
		}
		var rules []string
		if json.Unmarshal([]byte(rulesJSON), &rules) != nil {
			fail(w, 500, "Invalid scoring rules")
			return
		}
		rs, e := db.Query("SELECT id::text FROM league_teams WHERE division_id::text=$1 AND confirmed ORDER BY id", d)
		if e != nil {
			fail(w, 500, "Query failed")
			return
		}
		var teams []string
		for rs.Next() {
			var id string
			rs.Scan(&id)
			teams = append(teams, id)
		}
		rs.Close()
		rs, e = db.Query("SELECT home::text,away::text,home_score,away_score FROM fixtures WHERE division_id::text=$1 AND published AND home_score IS NOT NULL AND away_score IS NOT NULL", d)
		if e != nil {
			fail(w, 500, "Query failed")
			return
		}
		var results []scheduling.Result
		for rs.Next() {
			var v scheduling.Result
			rs.Scan(&v.Home, &v.Away, &v.HomeScore, &v.AwayScore)
			results = append(results, v)
		}
		rs.Close()
		rowsNames := map[string]string{}
		rs, e = db.Query("SELECT id::text,name FROM league_teams WHERE division_id::text=$1", d)
		if e != nil {
			fail(w, 500, "Query failed")
			return
		}
		for rs.Next() {
			var id, name string
			rs.Scan(&id, &name)
			rowsNames[id] = name
		}
		rs.Close()
		send(w, map[string]any{"table": scheduling.TableWithRules(teams, results, points, rules), "names": rowsNames, "tieBreakers": rules, "points": points})
	})
	m.HandleFunc("/v1/division-fixtures", func(w http.ResponseWriter, r *http.Request) {
		rows(w, `SELECT f.id::text,f.round,h.name AS home,a.name AS away,f.home_score,f.away_score,s.starts,p.name AS pitch FROM fixtures f JOIN league_teams h ON h.id=f.home JOIN league_teams a ON a.id=f.away LEFT JOIN division_slots s ON s.id=f.slot_id LEFT JOIN pitches p ON p.id=s.pitch_id WHERE f.division_id::text=$1 AND f.published ORDER BY f.round,s.starts`, r.URL.Query().Get("division"))
	})
}
