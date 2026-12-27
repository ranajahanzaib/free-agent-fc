package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"freeagentfc/internal/matchmaking"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"golang.org/x/crypto/bcrypt"
)

var db *sql.DB

func token() string {
	b := make([]byte, 32)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b)
}
func send(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, n int, s string) {
	w.WriteHeader(n)
	send(w, map[string]string{"error": s})
}
func body(r *http.Request, v any) bool {
	d := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 65536))
	return d.Decode(v) == nil
}
func uid(r *http.Request) string {
	c, e := r.Cookie("session")
	if e != nil {
		return ""
	}
	var id string
	db.QueryRow("SELECT user_id::text FROM sessions WHERE token=$1 AND expires>now()", c.Value).Scan(&id)
	return id
}
func rows(w http.ResponseWriter, q string, args ...any) {
	rs, e := db.Query(q, args...)
	if e != nil {
		fail(w, 500, "Database query failed")
		return
	}
	defer rs.Close()
	cols, _ := rs.Columns()
	out := []map[string]any{}
	for rs.Next() {
		vals := make([]any, len(cols))
		ptr := make([]any, len(cols))
		for i := range vals {
			ptr[i] = &vals[i]
		}
		if rs.Scan(ptr...) != nil {
			continue
		}
		m := map[string]any{}
		for i, k := range cols {
			if b, ok := vals[i].([]byte); ok {
				m[k] = string(b)
			} else {
				m[k] = vals[i]
			}
		}
		for _, key := range []string{"positions", "secondary_positions"} {
			if raw, ok := m[key].(string); ok {
				var positions []string
				if json.Unmarshal([]byte(raw), &positions) == nil {
					m[key] = positions
				}
			}
		}
		out = append(out, m)
	}
	send(w, out)
}
func main() {
	if e := validateEnvironment(); e != nil {
		log.Fatal(e)
	}
	var e error
	db, e = sql.Open("pgx", os.Getenv("DATABASE_URL"))
	if e != nil {
		log.Fatal(e)
	}
	if e = db.Ping(); e != nil {
		log.Fatal(e)
	}
	if e = initMatchQueries(context.Background(), os.Getenv("DATABASE_URL")); e != nil {
		log.Fatal(e)
	}
	addr := os.Getenv("API_LISTEN_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	fmt.Println("API listening on", addr)
	log.Fatal(http.ListenAndServe(addr, routes()))
}
func routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/environment", func(w http.ResponseWriter, r *http.Request) {
		zone := os.Getenv("CITY_TIMEZONE")
		if zone == "" {
			zone = "Europe/London"
		}
		send(w, map[string]any{"timezone": zone, "demo": os.Getenv("DEMO_MODE") == "true"})
	})
	paymentRoutes(mux)
	operations(mux)
	readModels(mux)
	matchOps(mux)
	coordination(mux)
	costRoutes(mux)
	storageRoutes(mux)
	lifecycleRoutes(mux)
	divisionRoutes(mux)
	accountRoutes(mux)
	equipmentRoutes(mux)
	squadRoutes(mux)
	checkinRoutes(mux)
	organizationRoutes(mux)
	disputeRoutes(mux)
	rescheduleRoutes(mux)
	dashboardRoutes(mux)
	matchDetailRoutes(mux)
	pitchRoutes(mux)
	freeAgentRoutes(mux)
	availabilityRoutes(mux)
	resultRoutes(mux)
	leagueFreeAgentRoutes(mux)
	mux.HandleFunc("/v1/matches", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			listMatches(w, r)
			return
		}
		if r.Method != "POST" {
			fail(w, 405, "Method not allowed")
			return
		}
		id := uid(r)
		var role string
		db.QueryRow("SELECT role FROM users WHERE id::text=$1", id).Scan(&role)
		if role != "organizer" && role != "admin" {
			fail(w, 403, "Organizer access required")
			return
		}
		var b struct {
			Title, Pitch, Kickoff  string
			Cost                   int
			Minutes                int
			Approval               bool
			Weeks                  int
			Instructions, Deadline string
			Level, PaymentDeadline string
			Capacity, Minimum      int
			Formation              []string
			ReliabilityReviewBelow *int
		}
		if !body(r, &b) || len(b.Title) < 3 || b.Cost < 0 || b.Minutes < 30 || b.Minutes > 240 {
			fail(w, 400, "Invalid match")
			return
		}
		if b.Weeks < 0 || b.Weeks > 12 {
			fail(w, 400, "Recurrence must be between 1 and 12 weeks")
			return
		}
		if b.Capacity == 0 {
			b.Capacity = 14
		}
		if b.Minimum == 0 {
			b.Minimum = min(14, b.Capacity)
		}
		if b.Level == "" {
			b.Level = "All levels"
		}
		if b.Capacity < 2 || b.Capacity > 100 || b.Minimum < 2 || b.Minimum > b.Capacity ||
			(b.Level != "All levels" && b.Level != "Casual" && b.Level != "Competitive") {
			fail(w, 400, "Invalid capacity or level")
			return
		}
		if b.ReliabilityReviewBelow != nil && (*b.ReliabilityReviewBelow < 0 || *b.ReliabilityReviewBelow > 100) {
			fail(w, 400, "Invalid reliability threshold")
			return
		}
		if len(b.Formation) == 0 {
			b.Formation = []string{"GK", "DEF", "DEF", "MID", "MID", "FWD", "FWD"}
		}
		if len(b.Formation) != 7 {
			fail(w, 400, "Formation must contain seven positions")
			return
		}
		for _, p := range b.Formation {
			if p != "GK" && p != "DEF" && p != "MID" && p != "FWD" {
				fail(w, 400, "Invalid formation")
				return
			}
		}
		kick, err := time.Parse(time.RFC3339, b.Kickoff)
		if err != nil || !kick.After(time.Now()) {
			fail(w, 400, "A future kickoff is required")
			return
		}
		for _, deadline := range []string{b.Deadline, b.PaymentDeadline} {
			if deadline != "" {
				d, e := time.Parse(time.RFC3339, deadline)
				if e != nil || !d.After(time.Now()) || d.After(kick) {
					fail(w, 400, "Invalid deadline")
					return
				}
			}
		}
		tx, e := db.Begin()
		if e != nil {
			fail(w, 500, "Transaction failed")
			return
		}
		defer tx.Rollback()
		var mid string
		recurrence := token()[:32]
		for i := 0; i < max(1, b.Weeks); i++ {
			var created string
			e = tx.QueryRow(`INSERT INTO matches(organizer,pitch_id,title,kickoff,cost,minutes,approval_required,recurrence_id,arrival_instructions,registration_deadline,capacity,minimum_players,level,formation,payment_deadline,reliability_review_below)
             VALUES($1,$2,$3,$4::timestamptz+$5*interval '1 week',$6,$7,$8,$9,$10,NULLIF($11,'')::timestamptz+$5*interval '1 week',$12,$13,$14,ARRAY(SELECT jsonb_array_elements_text($15::jsonb)),NULLIF($16,'')::timestamptz+$5*interval '1 week',$17) RETURNING id::text`,
				id, b.Pitch, b.Title, b.Kickoff, i, b.Cost, b.Minutes, b.Approval, recurrence, b.Instructions, b.Deadline, b.Capacity, b.Minimum, b.Level, mustJSON(b.Formation), b.PaymentDeadline, b.ReliabilityReviewBelow).Scan(&created)
			if e != nil {
				fail(w, 400, "Invalid pitch or kickoff")
				return
			}
			if i == 0 {
				mid = created
			}
		}
		if tx.Commit() != nil {
			fail(w, 500, "Match creation failed")
			return
		}
		send(w, map[string]string{"id": mid})
	})
	mux.HandleFunc("/v1/join", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			fail(w, 405, "Method not allowed")
			return
		}
		id := uid(r)
		if id == "" {
			fail(w, 401, "Sign in required")
			return
		}
		var verified bool
		if db.QueryRow("SELECT verified FROM users WHERE id::text=$1", id).Scan(&verified) != nil || !verified {
			fail(w, 403, "Verify your email before joining")
			return
		}
		var b struct{ Match string }
		if !body(r, &b) {
			fail(w, 400, "Invalid request")
			return
		}
		tx, e := db.Begin()
		if e != nil {
			fail(w, 500, "Transaction failed")
			return
		}
		defer tx.Rollback()
		var cap int
		var state string
		var approval bool
		if tx.QueryRow("SELECT capacity,state,approval_required FROM matches WHERE id::text=$1 AND kickoff>now() AND coalesce(registration_deadline,kickoff)>now() FOR UPDATE", b.Match).Scan(&cap, &state, &approval) != nil || state != "open" {
			fail(w, 409, "Match unavailable")
			return
		}
		var available bool
		if tx.QueryRow("SELECT player_available_at($1::uuid,kickoff,kickoff+minutes*interval '1 minute',$3) FROM matches WHERE id::text=$2", id, b.Match, cityZone()).Scan(&available) != nil || !available {
			fail(w, 409, "Match conflicts with your hard availability")
			return
		}
		var n int
		tx.QueryRow("SELECT count(*) FROM registrations WHERE match_id=$1 AND status='confirmed'", b.Match).Scan(&n)
		status := "confirmed"
		if n >= cap {
			status = "waitlisted"
		} else if approval {
			status = "pending"
		}
		var threshold sql.NullInt64
		if tx.QueryRow("SELECT reliability_review_below FROM matches WHERE id=$1", b.Match).Scan(&threshold) != nil {
			fail(w, 500, "Eligibility lookup failed")
			return
		}
		if threshold.Valid && status == "confirmed" {
			score, e := playerReliability(id)
			if e != nil {
				fail(w, 500, "Eligibility lookup failed")
				return
			}
			if score.Established && score.Percent < float64(threshold.Int64) {
				status = "pending"
			}
		}
		var charge int64
		tx.QueryRow("SELECT cost FROM matches WHERE id=$1", b.Match).Scan(&charge)
		var share sql.NullInt64
		tx.QueryRow("SELECT (shares->>$2::int)::bigint FROM cost_breakdowns WHERE match_id=$1", b.Match, n).Scan(&share)
		if share.Valid {
			charge = share.Int64
		}
		result, e := tx.Exec(`INSERT INTO registrations(match_id,user_id,status,charge) VALUES($1,$2,$3,$4)
		 ON CONFLICT(match_id,user_id) DO UPDATE SET status=excluded.status,charge=excluded.charge,created_at=now()
		 WHERE registrations.status IN ('withdrawn','rejected') AND registrations.payment='unpaid'`, b.Match, id, status, charge)
		if e != nil {
			fail(w, 409, "Already registered")
			return
		}
		if n, _ := result.RowsAffected(); n == 0 {
			fail(w, 409, "Already registered")
			return
		}
		tx.Exec("UPDATE invitations SET status='accepted' WHERE match_id::text=$1 AND user_id::text=$2 AND expires>now()", b.Match, id)
		if tx.Commit() != nil {
			fail(w, 500, "Commit failed")
			return
		}
		send(w, map[string]string{"status": status})
	})
	mux.HandleFunc("/v1/auth/", func(w http.ResponseWriter, r *http.Request) {
		action := strings.TrimPrefix(r.URL.Path, "/v1/auth/")
		if action == "me" {
			id := uid(r)
			if id == "" {
				send(w, nil)
				return
			}
			rows(w, "SELECT u.id::text,u.email,u.role,p.name,p.city,p.skill,array_to_json(p.positions)::text AS positions FROM users u LEFT JOIN profiles p ON p.user_id=u.id WHERE u.id::text=$1", id)
			return
		}
		if r.Method != "POST" {
			fail(w, 405, "Method not allowed")
			return
		}
		if action == "logout" {
			if c, e := r.Cookie("session"); e == nil {
				db.Exec("DELETE FROM sessions WHERE token=$1", c.Value)
			}
			http.SetCookie(w, &http.Cookie{Name: "session", Path: "/", MaxAge: -1})
			send(w, true)
			return
		}
		var b struct {
			Email, Password, Name, City string
			Adult                       bool
		}
		if !body(r, &b) {
			fail(w, 400, "Invalid request")
			return
		}
		b.Email = strings.ToLower(strings.TrimSpace(b.Email))
		var id string
		if action == "register" {
			if !b.Adult || len(b.Password) < 12 || !strings.Contains(b.Email, "@") || b.Name == "" || b.City == "" {
				fail(w, 400, "Adult confirmation, profile and 12-character password required")
				return
			}
			hash, e := bcrypt.GenerateFromPassword([]byte(b.Password), bcrypt.DefaultCost)
			if e != nil {
				fail(w, 400, "Invalid password")
				return
			}
			tx, e := db.Begin()
			if e != nil {
				fail(w, 500, "Database unavailable")
				return
			}
			defer tx.Rollback()
			if tx.QueryRow("INSERT INTO users(email,password) VALUES($1,$2) RETURNING id::text", b.Email, string(hash)).Scan(&id) != nil {
				fail(w, 409, "Email unavailable")
				return
			}
			if _, e = tx.Exec("INSERT INTO profiles(user_id,name,city,skill,adult) VALUES($1,$2,$3,3,true)", id, b.Name, b.City); e != nil {
				fail(w, 500, "Profile failed")
				return
			}
			verify := token()
			if _, e = tx.Exec("UPDATE users SET token=$1,token_kind='verify',token_expires=now()+interval '24 hours' WHERE id=$2", digest(verify), id); e != nil {
				fail(w, 500, "Verification failed")
				return
			}
			if _, e = tx.Exec("INSERT INTO jobs(kind,payload) VALUES('verify',jsonb_build_object('user',$1::text,'token',$2::text))", id, verify); e != nil {
				fail(w, 500, "Verification failed")
				return
			}
			if tx.Commit() != nil {
				fail(w, 500, "Registration failed")
				return
			}
		} else if action == "login" {
			var hash string
			if db.QueryRow("SELECT id::text,password FROM users WHERE email=$1", b.Email).Scan(&id, &hash) != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(b.Password)) != nil {
				fail(w, 401, "Invalid credentials")
				return
			}
		} else {
			fail(w, 404, "Unknown action")
			return
		}
		t := token()
		_, e := db.Exec("INSERT INTO sessions VALUES($1,$2,now()+interval '7 days')", t, id)
		if e != nil {
			fail(w, 500, "Session failed")
			return
		}
		http.SetCookie(w, &http.Cookie{Name: "session", Value: t, Path: "/", HttpOnly: true, Secure: os.Getenv("COOKIE_SECURE") == "true", SameSite: http.SameSiteLaxMode, MaxAge: 604800})
		send(w, map[string]string{"id": id})
	})
	mux.HandleFunc("/v1/mine", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		if id == "" {
			fail(w, 401, "Sign in required")
			return
		}
		rows(w, `SELECT r.match_id::text,r.status,r.team,r.position,r.payment,r.attendance,
		 m.arrival_instructions AS instructions,
		 (SELECT p.name FROM match_roles a JOIN profiles p ON p.user_id=a.user_id WHERE a.match_id=m.id AND a.kind='referee' AND a.accepted) AS referee,
		 (SELECT p.name FROM match_roles a JOIN profiles p ON p.user_id=a.user_id WHERE a.match_id=m.id AND a.kind='kit' AND a.accepted) AS kit_holder
		 FROM registrations r JOIN matches m ON m.id=r.match_id WHERE r.user_id::text=$1`, id)
	})
	mux.HandleFunc("/v1/pitches", func(w http.ResponseWriter, r *http.Request) {
		rows(w, "SELECT id::text,name,city,surface,indoor,lat,lng,lighting,facilities,accessibility,booking_policy,hourly,(photo_key IS NOT NULL) AS has_photo FROM pitches WHERE ($1='' OR name ILIKE '%'||$1||'%' OR city ILIKE '%'||$1||'%') ORDER BY name", r.URL.Query().Get("q"))
	})
	mux.HandleFunc("/v1/players", func(w http.ResponseWriter, r *http.Request) {
		role := roleOf(uid(r))
		if role != "organizer" && role != "admin" {
			fail(w, 403, "Organizer required")
			return
		}
		rows(w, `SELECT user_id::text,name,city,array_to_json(positions)::text AS positions,skill,referee,availability
		 FROM profiles WHERE ($1='' OR name ILIKE '%'||$1||'%' OR city ILIKE '%'||$1||'%')
		 AND ($2::boolean=false OR referee) ORDER BY name LIMIT 1000`, r.URL.Query().Get("q"), r.URL.Query().Get("referee") == "true")
	})
	mux.HandleFunc("/v1/draft", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		var role string
		db.QueryRow("SELECT role FROM users WHERE id::text=$1", id).Scan(&role)
		if r.Method != "POST" || (role != "organizer" && role != "admin") {
			fail(w, 403, "Organizer required")
			return
		}
		var b struct {
			Match       string
			Seed        int64
			Publish     bool
			Assignments []matchmaking.Assignment
			Formation   []string
			Locked      []matchmaking.Assignment
			Groups      [][]string
			Republish   bool
		}
		if !body(r, &b) {
			fail(w, 400, "Invalid request")
			return
		}
		tx, e := db.Begin()
		if e != nil {
			fail(w, 500, "Transaction failed")
			return
		}
		defer tx.Rollback()
		var owner, state string
		if tx.QueryRow("SELECT coalesce(organizer::text,''),state FROM matches WHERE id::text=$1 FOR UPDATE", b.Match).Scan(&owner, &state) != nil ||
			!canManageOwner(id, owner) {
			fail(w, 403, "Match access denied")
			return
		}
		if state == "cancelled" || state == "completed" {
			fail(w, 409, "Match unavailable")
			return
		}
		var unavailable int
		if tx.QueryRow(`SELECT count(*) FROM registrations r JOIN matches m ON m.id=r.match_id
         WHERE m.id::text=$1 AND r.status='confirmed' AND NOT player_available_at(r.user_id,m.kickoff,m.kickoff+m.minutes*interval '1 minute',$2)`, b.Match, cityZone()).Scan(&unavailable) != nil || unavailable > 0 {
			fail(w, 409, "A confirmed player has conflicting availability")
			return
		}
		rs, e := tx.Query(`SELECT p.user_id::text,p.skill,array_to_string(p.positions,','),p.keeper,array_to_string(p.secondary_positions,',') FROM profiles p JOIN registrations r ON r.user_id=p.user_id WHERE r.match_id::text=$1 AND r.status='confirmed' ORDER BY p.user_id`, b.Match)
		if e != nil {
			fail(w, 500, "Query failed")
			return
		}
		var ps []matchmaking.Player
		for rs.Next() {
			var p matchmaking.Player
			var pos, secondary string
			rs.Scan(&p.ID, &p.Skill, &pos, &p.Keeper, &secondary)
			p.Secondary = strings.Split(secondary, ",")
			p.Positions = strings.Split(pos, ",")
			ps = append(ps, p)
		}
		rs.Close()
		options := matchmaking.Options{Seed: b.Seed, Formation: b.Formation, Locked: b.Locked, Groups: b.Groups}
		result := matchmaking.Build(ps, options)
		if b.Publish && len(b.Assignments) > 0 {
			if len(b.Assignments) != 14 {
				fail(w, 400, "Exactly fourteen assignments required")
				return
			}
			for _, lock := range b.Locked {
				found := false
				for _, a := range b.Assignments {
					if a == lock {
						found = true
						break
					}
				}
				if !found {
					fail(w, 400, "Locked assignment changed")
					return
				}
			}
			validation := options
			validation.Locked = b.Assignments
			validated := matchmaking.Build(ps, validation)
			if len(validated.Assignments) != 14 {
				fail(w, 400, "Assignments violate constraints")
				return
			}
			result = validated
		}
		a := result.Assignments
		j, _ := json.Marshal(a)

		var published bool
		if tx.QueryRow("SELECT EXISTS(SELECT 1 FROM drafts WHERE match_id::text=$1 AND published)", b.Match).Scan(&published) != nil {
			fail(w, 500, "Draft lookup failed")
			return
		}
		if b.Publish && published && !b.Republish {
			fail(w, 409, "Published teams require explicit replacement")
			return
		}
		if b.Publish && len(a) != 14 {
			fail(w, 409, "Fourteen starters required to publish")
			return
		}
		if _, e = tx.Exec("INSERT INTO drafts(match_id,seed,assignments,published,options,evaluation) VALUES($1,$2,$3,$4,$5,$6)", b.Match, b.Seed, string(j), b.Publish, mustJSON(options), mustJSON(result.Evaluation)); e != nil {
			fail(w, 400, "Invalid draft")
			return
		}
		if b.Publish {
			if _, e = tx.Exec("UPDATE registrations SET team=NULL,position=NULL WHERE match_id::text=$1", b.Match); e != nil {
				fail(w, 500, "Reset assignments failed")
				return
			}
			for _, v := range a {
				if _, e = tx.Exec("UPDATE registrations SET team=$1,position=$2 WHERE match_id=$3 AND user_id=$4", v.Team, v.Position, b.Match, v.Player); e != nil {
					fail(w, 500, "Publish failed")
					return
				}
			}
			if _, e = tx.Exec("INSERT INTO notifications(user_id,message) SELECT user_id,'Team assignments have been published or updated' FROM registrations WHERE match_id::text=$1 AND status='confirmed'", b.Match); e != nil {
				fail(w, 500, "Notification failed")
				return
			}
		}
		if tx.Commit() != nil {
			fail(w, 500, "Commit failed")
			return
		}
		send(w, result)
	})
	mux.HandleFunc("/v1/draft-history", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		role := roleOf(id)
		if role != "organizer" && role != "admin" {
			fail(w, 403, "Organizer required")
			return
		}
		rows(w, `SELECT d.id::text,d.seed,d.assignments::text,d.options::text,d.evaluation::text,d.published,d.created_at FROM drafts d JOIN matches m ON m.id=d.match_id WHERE d.match_id::text=$1 AND can_manage_owner($2,m.organizer::text) ORDER BY d.created_at DESC LIMIT 30`, r.URL.Query().Get("match"), id)
	})
	mux.HandleFunc("/v1/notifications", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		if id == "" {
			fail(w, 401, "Sign in required")
			return
		}
		if r.Method == "POST" {
			var b struct{ ID string }
			if !body(r, &b) {
				fail(w, 400, "Invalid notification")
				return
			}
			res, e := db.Exec("UPDATE notifications SET read=true WHERE id::text=$1 AND user_id::text=$2", b.ID, id)
			if e != nil {
				fail(w, 500, "Update failed")
				return
			}
			if n, _ := res.RowsAffected(); n == 0 {
				fail(w, 404, "Notification unavailable")
				return
			}
			send(w, true)
			return
		}
		if r.Method != "GET" {
			fail(w, 405, "Method not allowed")
			return
		}
		rows(w, "SELECT id::text,message,read,created_at FROM notifications WHERE user_id::text=$1 ORDER BY created_at DESC", id)
	})
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if db.Ping() != nil {
			fail(w, 503, "Unavailable")
			return
		}
		send(w, "ok")
	})
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			origin := r.Header.Get("Origin")
			if origin != "" && origin != os.Getenv("WEB_ORIGIN") {
				fail(w, 403, "Origin rejected")
				return
			}
		}
		mux.ServeHTTP(w, r)
	})
	return protect(h)
}
