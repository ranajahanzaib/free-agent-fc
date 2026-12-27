package main

import (
	"net/http"
	"strings"
)

func pitchRoutes(m *http.ServeMux) {
	m.HandleFunc("/v1/manage-pitches", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		role := roleOf(id)
		if role != "organizer" && role != "admin" {
			fail(w, 403, "Organizer required")
			return
		}
		if r.Method == "GET" {
			rows(w, `SELECT p.id::text,p.name,p.city,p.address,p.lat,p.lng,p.surface,p.indoor,p.hourly,p.lighting,p.facilities,
    p.accessibility,p.booking_policy,p.contact FROM pitches p JOIN organizations o ON o.id=p.organization_id
    WHERE can_manage_owner($1,o.owner::text) ORDER BY p.name`, id)
			return
		}
		var b struct {
			ID, Name, City, Address, Surface, Facilities, Accessibility, BookingPolicy, Contact string
			Lat, Lng                                                                            float64
			Hourly                                                                              int
			Indoor, Lighting                                                                    bool
		}
		if r.Method != "POST" || !body(r, &b) || strings.TrimSpace(b.Name) == "" || strings.TrimSpace(b.City) == "" ||
			strings.TrimSpace(b.Address) == "" || b.Surface == "" || b.Lat < -90 || b.Lat > 90 || b.Lng < -180 || b.Lng > 180 || b.Hourly < 0 {
			fail(w, 400, "Invalid pitch details")
			return
		}
		var result string
		if b.ID == "" {
			e := db.QueryRow(`INSERT INTO pitches(name,city,address,lat,lng,surface,indoor,hourly,lighting,facilities,accessibility,booking_policy,contact,organization_id)
    SELECT $1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,id FROM organizations WHERE owner::text=$14 RETURNING id::text`,
				b.Name, b.City, b.Address, b.Lat, b.Lng, b.Surface, b.Indoor, b.Hourly, b.Lighting, b.Facilities, b.Accessibility, b.BookingPolicy, b.Contact, id).Scan(&result)
			if e != nil {
				fail(w, 400, "Pitch could not be created")
				return
			}
		} else {
			e := db.QueryRow(`UPDATE pitches p SET name=$1,city=$2,address=$3,lat=$4,lng=$5,surface=$6,indoor=$7,hourly=$8,
    lighting=$9,facilities=$10,accessibility=$11,booking_policy=$12,contact=$13 FROM organizations o
    WHERE p.id::text=$14 AND o.id=p.organization_id AND can_manage_owner($15,o.owner::text) RETURNING p.id::text`,
				b.Name, b.City, b.Address, b.Lat, b.Lng, b.Surface, b.Indoor, b.Hourly, b.Lighting, b.Facilities, b.Accessibility, b.BookingPolicy, b.Contact, b.ID, id).Scan(&result)
			if e != nil {
				fail(w, 403, "Pitch unavailable")
				return
			}
		}
		send(w, map[string]string{"id": result})
	})
}
