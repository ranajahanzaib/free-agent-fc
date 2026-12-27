package main

import (
	"net/http"
	"os"
)

func cityZone() string {
	if zone := os.Getenv("CITY_TIMEZONE"); zone != "" {
		return zone
	}
	return "Europe/London"
}

func availabilityRoutes(m *http.ServeMux) {
	m.HandleFunc("/v1/availability", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		if id == "" {
			fail(w, 401, "Sign in required")
			return
		}
		if r.Method == "GET" {
			rows(w, "SELECT id::text,weekday,starts::text,ends::text,hard FROM player_availability WHERE user_id::text=$1 ORDER BY weekday,starts", id)
			return
		}
		var b struct {
			Action, ID, Starts, Ends string
			Weekday                  int
			Hard                     bool
		}
		if r.Method != "POST" || !body(r, &b) {
			fail(w, 400, "Invalid availability")
			return
		}
		if b.Action == "delete" {
			res, e := db.Exec("DELETE FROM player_availability WHERE id::text=$1 AND user_id::text=$2", b.ID, id)
			if e != nil {
				fail(w, 500, "Delete failed")
				return
			}
			if n, _ := res.RowsAffected(); n == 0 {
				fail(w, 404, "Window unavailable")
				return
			}
		} else if b.Action == "add" {
			if b.Weekday < 0 || b.Weekday > 6 {
				fail(w, 400, "Invalid weekday")
				return
			}
			if _, e := db.Exec("INSERT INTO player_availability(user_id,weekday,starts,ends,hard) VALUES($1,$2,$3,$4,$5)", id, b.Weekday, b.Starts, b.Ends, b.Hard); e != nil {
				fail(w, 400, "Invalid time window")
				return
			}
		} else {
			fail(w, 400, "Unknown action")
			return
		}
		send(w, true)
	})
}
