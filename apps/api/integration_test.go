package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	stripe "github.com/stripe/stripe-go/v82"
	"github.com/stripe/stripe-go/v82/webhook"
	"golang.org/x/crypto/bcrypt"
)

func testDatabase(t *testing.T) {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	admin, e := sql.Open("pgx", dsn)
	if e != nil {
		t.Fatal(e)
	}
	schema := "test_" + token()[:16]
	if _, e = admin.Exec("CREATE SCHEMA " + schema); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		if db != nil {
			db.Close()
		}
		admin.Exec("DROP SCHEMA " + schema + " CASCADE")
		admin.Close()
	})
	u, e := url.Parse(dsn)
	if e != nil {
		t.Fatal(e)
	}
	q := u.Query()
	q.Set("search_path", schema+",public")
	u.RawQuery = q.Encode()
	db, e = sql.Open("pgx", u.String())
	if e != nil {
		t.Fatal(e)
	}
	files, e := filepath.Glob("../../db/migrations/*.sql")
	if e != nil {
		t.Fatal(e)
	}
	for _, f := range files {
		b, e := os.ReadFile(f)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = db.Exec(string(b)); e != nil {
			t.Fatalf("%s: %v", f, e)
		}
	}
}
func testUser(t *testing.T, email, role string) (string, *http.Cookie) {
	t.Helper()
	var id string
	hash, _ := bcrypt.GenerateFromPassword([]byte("TestPassword123!"), bcrypt.MinCost)
	if e := db.QueryRow("INSERT INTO users(email,password,role,verified) VALUES($1,$2,$3,true) RETURNING id::text", email, string(hash), role).Scan(&id); e != nil {
		t.Fatal(e)
	}
	if _, e := db.Exec("INSERT INTO profiles(user_id,name,city,skill,adult) VALUES($1,$2,'London',3,true)", id, email); e != nil {
		t.Fatal(e)
	}
	tok := token()
	if _, e := db.Exec("INSERT INTO sessions VALUES($1,$2,now()+interval '1 day')", tok, id); e != nil {
		t.Fatal(e)
	}
	return id, &http.Cookie{Name: "session", Value: tok}
}
func call(h http.Handler, path string, c *http.Cookie, data any) *httptest.ResponseRecorder {
	b, _ := json.Marshal(data)
	r := httptest.NewRequest("POST", "/v1/"+path, bytes.NewReader(b))
	if c != nil {
		r.AddCookie(c)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestOrganizationIsolation(t *testing.T) {
	testDatabase(t)
	h := routes()
	owner, ownerCookie := testUser(t, "owner@example.test", "organizer")
	other, otherCookie := testUser(t, "other@example.test", "admin")
	var org, pitch, match string
	if db.QueryRow("SELECT id::text FROM organizations WHERE owner::text=$1", owner).Scan(&org) != nil {
		t.Fatal("organization not provisioned")
	}
	if db.QueryRow("INSERT INTO pitches(name,city,address,lat,lng,surface,hourly) VALUES('Pitch','London','Venue',51,-.1,'3G',10000) RETURNING id::text").Scan(&pitch) != nil {
		t.Fatal("pitch creation failed")
	}
	if db.QueryRow("INSERT INTO matches(organizer,pitch_id,title,kickoff,cost) VALUES($1,$2,'Private',now()+interval '1 day',1000) RETURNING id::text", owner, pitch).Scan(&match) != nil {
		t.Fatal("match creation failed")
	}
	w := call(h, "transition", otherCookie, map[string]string{"match": match, "state": "closed"})
	if w.Code != 403 {
		t.Fatalf("unrelated administrator accessed match: %d", w.Code)
	}
	w = call(h, "organization", ownerCookie, map[string]string{"action": "add", "organization": org, "email": "other@example.test", "role": "admin"})
	if w.Code != 200 || !canManageOwner(other, owner) {
		t.Fatalf("membership failed: %d %s", w.Code, w.Body.String())
	}
	w = call(h, "transition", otherCookie, map[string]string{"match": match, "state": "closed"})
	if w.Code != 200 {
		t.Fatalf("delegated access failed: %d %s", w.Code, w.Body.String())
	}
	w = call(h, "organization", ownerCookie, map[string]string{"action": "remove", "organization": org, "email": "other@example.test"})
	if w.Code != 200 || canManageOwner(other, owner) {
		t.Fatal("membership removal failed")
	}
}

func TestAttendanceDispute(t *testing.T) {
	testDatabase(t)
	h := routes()
	owner, org := testUser(t, "organizer@example.test", "organizer")
	player, p := testUser(t, "player@example.test", "player")
	_, other := testUser(t, "other@example.test", "admin")
	var pitch, match string
	if db.QueryRow("INSERT INTO pitches(name,city,address,lat,lng,surface,hourly) VALUES('Pitch','London','Venue',51,-.1,'3G',10000) RETURNING id::text").Scan(&pitch) != nil {
		t.Fatal("pitch")
	}
	if db.QueryRow("INSERT INTO matches(organizer,pitch_id,title,kickoff,cost,state) VALUES($1,$2,'Past',now()-interval '1 day',1000,'completed') RETURNING id::text", owner, pitch).Scan(&match) != nil {
		t.Fatal("match")
	}
	if _, e := db.Exec("INSERT INTO registrations(match_id,user_id,attendance) VALUES($1,$2,'no_show')", match, player); e != nil {
		t.Fatal(e)
	}
	w := call(h, "attendance-disputes", p, map[string]string{"action": "open", "match": match, "reason": "I attended the match"})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var dispute string
	if db.QueryRow("SELECT id::text FROM attendance_disputes WHERE match_id=$1", match).Scan(&dispute) != nil {
		t.Fatal("dispute")
	}
	data := map[string]string{"action": "resolve", "dispute": dispute, "status": "attended", "reason": "Verified by organizer"}
	if w = call(h, "attendance-disputes", other, data); w.Code != 403 {
		t.Fatal("cross workspace resolution", w.Code)
	}
	if w = call(h, "attendance-disputes", org, data); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var status string
	db.QueryRow("SELECT attendance FROM registrations WHERE match_id=$1 AND user_id=$2", match, player).Scan(&status)
	if status != "attended" {
		t.Fatal(status)
	}
}

func TestPitchAndMatchDetails(t *testing.T) {
	testDatabase(t)
	h := routes()
	_, org := testUser(t, "pitch-owner@example.test", "organizer")
	w := call(h, "manage-pitches", org, map[string]any{"name": "Test pitch", "city": "London", "address": "Sports centre", "surface": "3G", "lat": 51.5, "lng": -.1, "hourly": 9800})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var pitch map[string]string
	json.Unmarshal(w.Body.Bytes(), &pitch)
	w = call(h, "matches", org, map[string]any{"title": "Test game", "pitch": pitch["id"], "kickoff": time.Now().Add(time.Hour).UTC().Format(time.RFC3339), "minutes": 90, "cost": 1000, "capacity": 16, "minimum": 14})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var match map[string]string
	json.Unmarshal(w.Body.Bytes(), &match)
	r := httptest.NewRequest("GET", "/v1/match-details?match="+match["id"], nil)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 || !bytes.Contains(w.Body.Bytes(), []byte("positions")) {
		t.Fatal(w.Code, w.Body.String())
	}
	if _, e := db.Exec("UPDATE profiles SET available_for_games=true"); e != nil {
		t.Fatal(e)
	}
	r = httptest.NewRequest("GET", "/v1/free-agents", nil)
	r.AddCookie(org)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 || !bytes.Contains(w.Body.Bytes(), []byte("pitch-owner")) {
		t.Fatal(w.Code, w.Body.String())
	}
	_, player := testUser(t, "availability@example.test", "player")
	w = call(h, "availability", player, map[string]any{"action": "add", "weekday": 0, "starts": "00:00", "ends": "00:01", "hard": true})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	w = call(h, "join", player, map[string]string{"match": match["id"]})
	if w.Code != 409 {
		t.Fatal("hard availability ignored", w.Code, w.Body.String())
	}
	if _, e := db.Exec("DELETE FROM player_availability"); e != nil {
		t.Fatal(e)
	}
	w = call(h, "join", player, map[string]string{"match": match["id"]})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if _, e := db.Exec("UPDATE matches SET state='in_progress' WHERE id=$1", match["id"]); e != nil {
		t.Fatal(e)
	}
	w = call(h, "match-result", org, map[string]any{"match": match["id"], "home": 2, "away": 1})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
}

func TestLeagueFreeAgentApplication(t *testing.T) {
	testDatabase(t)
	h := routes()
	owner, admin := testUser(t, "league@example.test", "admin")
	player, session := testUser(t, "free@example.test", "player")
	var league, division, team string
	if db.QueryRow("INSERT INTO leagues(name,owner,starts) VALUES('League',$1,current_date) RETURNING id::text", owner).Scan(&league) != nil {
		t.Fatal("league")
	}
	if db.QueryRow("INSERT INTO divisions(league_id,name,starts,ends) VALUES($1,'Division',current_date,current_date+30) RETURNING id::text", league).Scan(&division) != nil {
		t.Fatal("division")
	}
	if db.QueryRow("INSERT INTO league_teams(league_id,division_id,name,confirmed) VALUES($1,$2,'Team',true) RETURNING id::text", league, division).Scan(&team) != nil {
		t.Fatal("team")
	}
	w := call(h, "league-free-agents", session, map[string]string{"action": "apply", "division": division})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	w = call(h, "divisions", admin, map[string]string{"action": "roster", "division": division, "team": team, "user": player})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var status string
	if db.QueryRow("SELECT status FROM league_free_agent_requests WHERE division_id=$1 AND user_id=$2", division, player).Scan(&status) != nil || status != "assigned" {
		t.Fatal(status)
	}
}
func TestRegistrationAndLeagueLifecycle(t *testing.T) {
	testDatabase(t)
	h := routes()
	owner, organizer := testUser(t, "org@example.test", "admin")
	_, p1 := testUser(t, "one@example.test", "player")
	_, p2 := testUser(t, "two@example.test", "player")
	var pitch, match string
	if e := db.QueryRow("INSERT INTO pitches(name,city,address,lat,lng,surface,hourly) VALUES('Pitch','London','Venue',51,-.1,'3G',10000) RETURNING id::text").Scan(&pitch); e != nil {
		t.Fatal(e)
	}
	w := call(h, "matches", organizer, map[string]any{"title": "Test match", "pitch": pitch, "kickoff": time.Now().Add(48 * time.Hour), "minutes": 90, "cost": 1000, "weeks": 2, "approval": true})
	if w.Code != 200 {
		t.Fatalf("create %d %s", w.Code, w.Body.String())
	}
	var created map[string]string
	json.Unmarshal(w.Body.Bytes(), &created)
	match = created["id"]
	for _, c := range []*http.Cookie{p1, p2} {
		w = call(h, "join", c, map[string]string{"match": match})
		if w.Code != 200 || !bytes.Contains(w.Body.Bytes(), []byte("pending")) {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	var player string
	db.QueryRow("SELECT user_id::text FROM registrations WHERE match_id=$1 LIMIT 1", match).Scan(&player)
	w = call(h, "registration-action", p1, map[string]string{"match": match, "user": player, "action": "approve"})
	if w.Code != 403 {
		t.Fatal("unauthorized approval", w.Code)
	}
	w = call(h, "registration-action", organizer, map[string]string{"match": match, "user": player, "action": "approve"})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var league string
	if e := db.QueryRow("INSERT INTO leagues(name,owner,starts) VALUES('League',$1,current_date) RETURNING id::text", owner).Scan(&league); e != nil {
		t.Fatal(e)
	}
	w = call(h, "divisions", organizer, map[string]any{"action": "create", "league": league, "name": "Division", "starts": "2030-01-01", "ends": "2030-12-31"})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	json.Unmarshal(w.Body.Bytes(), &created)
	division := created["id"]
	w = call(h, "divisions", organizer, map[string]string{"action": "readiness", "division": division})
	if w.Code != 200 || !bytes.Contains(w.Body.Bytes(), []byte("required")) {
		t.Fatal(w.Code, w.Body.String())
	}
	w = call(h, "divisions", organizer, map[string]string{"action": "generate", "division": division})
	if w.Code != 409 {
		t.Fatal("unready division launched", w.Code, w.Body.String())
	}
}
func TestConcurrentCapacity(t *testing.T) {
	testDatabase(t)
	h := routes()
	owner, _ := testUser(t, "owner@example.test", "organizer")
	var pitch, match string
	db.QueryRow("INSERT INTO pitches(name,city,address,lat,lng,surface,hourly) VALUES('Pitch','London','Venue',51,-.1,'3G',10000) RETURNING id::text").Scan(&pitch)
	db.QueryRow("INSERT INTO matches(organizer,pitch_id,title,kickoff,cost,capacity) VALUES($1,$2,'Test',now()+interval '1 day',100,2) RETURNING id::text", owner, pitch).Scan(&match)
	var cookies []*http.Cookie
	for i := 0; i < 8; i++ {
		_, c := testUser(t, fmt.Sprintf("p%d@example.test", i), "player")
		cookies = append(cookies, c)
	}
	var wg sync.WaitGroup
	for _, c := range cookies {
		wg.Add(1)
		go func(c *http.Cookie) {
			defer wg.Done()
			w := call(h, "join", c, map[string]string{"match": match})
			if w.Code != 200 {
				t.Errorf("join %d %s", w.Code, w.Body.String())
			}
		}(c)
	}
	wg.Wait()
	var n int
	db.QueryRow("SELECT count(*) FROM registrations WHERE match_id=$1 AND status='confirmed'", match).Scan(&n)
	if n != 2 {
		t.Fatal("capacity", n)
	}
}

func TestSeed(t *testing.T) {
	testDatabase(t)
	seed, e := os.ReadFile("../../db/seed.sql")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(string(seed)); e != nil {
		t.Fatal(e)
	}
	for table, want := range map[string]int{"users": 250, "pitches": 12, "divisions": 4, "equipment": 6} {
		var n int
		if e = db.QueryRow("SELECT count(*) FROM " + table).Scan(&n); e != nil || n != want {
			t.Fatalf("%s: %d %v", table, n, e)
		}
	}
}

func seedCookie(t *testing.T, email string) *http.Cookie {
	t.Helper()
	var id string
	if e := db.QueryRow("SELECT id::text FROM users WHERE email=$1", email).Scan(&id); e != nil {
		t.Fatal(e)
	}
	tok := token()
	if _, e := db.Exec("INSERT INTO sessions VALUES($1,$2,now()+interval '1 day')", tok, id); e != nil {
		t.Fatal(e)
	}
	return &http.Cookie{Name: "session", Value: tok}
}
func TestSeedWorkflows(t *testing.T) {
	testDatabase(t)
	b, e := os.ReadFile("../../db/seed.sql")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(string(b)); e != nil {
		t.Fatal(e)
	}
	t.Setenv("DEMO_MODE", "true")
	h := routes()
	admin := seedCookie(t, "league@demo.local")
	org := seedCookie(t, "organizer@demo.local")
	var division string
	db.QueryRow("SELECT id::text FROM divisions WHERE name='Division 2'").Scan(&division)
	w := call(h, "divisions", admin, map[string]any{"action": "generate", "division": division})
	if w.Code != 200 {
		t.Fatalf("generate %d %s", w.Code, w.Body.String())
	}
	var fixture string
	db.QueryRow("SELECT id::text FROM fixtures WHERE division_id=$1 LIMIT 1", division).Scan(&fixture)
	w = call(h, "divisions", admin, map[string]any{"action": "result", "division": division, "fixture": fixture, "home": 3, "away": 1})
	if w.Code != 200 {
		t.Fatalf("result %d %s", w.Code, w.Body.String())
	}
	var owner, match, player string
	db.QueryRow("SELECT id::text FROM users WHERE email='organizer@demo.local'").Scan(&owner)
	db.QueryRow("INSERT INTO matches(organizer,pitch_id,title,kickoff,cost) SELECT $1,id,'Check-in test',now()+interval '5 minutes',1000 FROM pitches LIMIT 1 RETURNING id::text", owner).Scan(&match)
	db.QueryRow("SELECT id::text FROM users WHERE email='player@demo.local'").Scan(&player)
	if _, e = db.Exec("INSERT INTO registrations(match_id,user_id,charge) VALUES($1,$2,1000)", match, player); e != nil {
		t.Fatal(e)
	}
	w = call(h, "demo-pay", seedCookie(t, "player@demo.local"), map[string]string{"match": match})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	w = call(h, "refund", org, map[string]any{"match": match, "user": player, "amount": 400, "reason": "Partial refund", "key": "test-refund-unique-key"})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	w = call(h, "refund", org, map[string]any{"match": match, "user": player, "amount": 400, "reason": "Partial refund", "key": "test-refund-unique-key"})
	if w.Code != 200 {
		t.Fatal("retry", w.Code, w.Body.String())
	}
	w = call(h, "checkin-code", org, map[string]string{"match": match})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var response map[string]string
	json.Unmarshal(w.Body.Bytes(), &response)
	u, _ := url.Parse(response["url"])
	w = call(h, "checkin", seedCookie(t, "player@demo.local"), map[string]string{"token": u.Query().Get("checkin")})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
}

func TestDraftAndSignedWebhook(t *testing.T) {
	testDatabase(t)
	owner, org := testUser(t, "organizer@example.test", "organizer")
	var pitch, match, player string
	if e := db.QueryRow("INSERT INTO pitches(name,city,address,lat,lng,surface,hourly) VALUES('Pitch','London','Venue',51,-.1,'3G',10000) RETURNING id::text").Scan(&pitch); e != nil {
		t.Fatal(e)
	}
	if e := db.QueryRow("INSERT INTO matches(organizer,pitch_id,title,kickoff,cost) VALUES($1,$2,'Test',now()+interval '1 day',1000) RETURNING id::text", owner, pitch).Scan(&match); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 14; i++ {
		u, _ := testUser(t, fmt.Sprintf("p%d@example.test", i), "player")
		if i == 0 {
			player = u
		}
		if _, e := db.Exec("INSERT INTO registrations(match_id,user_id) VALUES($1,$2)", match, u); e != nil {
			t.Fatal(e)
		}
	}
	h := routes()
	w := call(h, "draft", org, map[string]any{"match": match, "seed": 42})
	if w.Code != 200 {
		t.Fatalf("draft %d %s", w.Code, w.Body.String())
	}
	var result struct {
		Assignments json.RawMessage `json:"assignments"`
	}
	json.Unmarshal(w.Body.Bytes(), &result)
	w = call(h, "draft", org, map[string]any{"match": match, "seed": 42, "publish": true, "assignments": result.Assignments})
	if w.Code != 200 {
		t.Fatalf("publish %d %s", w.Code, w.Body.String())
	}
	w = call(h, "draft", org, map[string]any{"match": match, "seed": 42, "publish": true, "assignments": result.Assignments})
	if w.Code != 409 {
		t.Fatal("silent republish", w.Code)
	}
	if _, e := db.Exec("UPDATE registrations SET checkout='cs_test_example' WHERE match_id=$1 AND user_id=$2", match, player); e != nil {
		t.Fatal(e)
	}
	t.Setenv("STRIPE_WEBHOOK_SECRET", "whsec_test")
	event := map[string]any{"id": "evt_test", "object": "event", "api_version": stripe.APIVersion, "type": "checkout.session.completed", "data": map[string]any{"object": map[string]any{"id": "cs_test_example", "object": "checkout.session", "payment_status": "paid", "currency": "gbp", "amount_total": 1000, "payment_intent": "pi_test_example", "metadata": map[string]string{"match": match, "user": player}}}}
	payload, _ := json.Marshal(event)
	signed := webhook.GenerateTestSignedPayload(&webhook.UnsignedPayload{Payload: payload, Secret: "whsec_test", Timestamp: time.Now()})
	for i := 0; i < 2; i++ {
		r := httptest.NewRequest("POST", "/v1/stripe-webhook", bytes.NewReader(payload))
		r.Header.Set("Stripe-Signature", signed.Header)
		w = httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 200 {
			t.Fatalf("webhook %d %s", w.Code, w.Body.String())
		}
	}
	var n int
	if e := db.QueryRow("SELECT count(*) FROM payments WHERE match_id=$1 AND user_id=$2", match, player).Scan(&n); e != nil || n != 1 {
		t.Fatal("ledger", n, e)
	}
}
