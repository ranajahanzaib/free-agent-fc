package main

import (
	"context"
	"freeagentfc/internal/queries"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

var matchQueries *queries.Queries

func initMatchQueries(ctx context.Context, url string) error {
	pool, e := pgxpool.New(ctx, url)
	if e != nil {
		return e
	}
	matchQueries = queries.New(pool)
	return nil
}
func listMatches(w http.ResponseWriter, r *http.Request) {
	data, e := matchQueries.ListUpcomingMatches(r.Context())
	if e != nil {
		fail(w, 500, "Unable to load matches")
		return
	}
	if data == nil {
		data = []queries.ListUpcomingMatchesRow{}
	}
	out := make([]map[string]any, 0, len(data))
	for _, v := range data {
		out = append(out, map[string]any{"id": v.ID, "title": v.Title, "kickoff": v.Kickoff, "minutes": v.Minutes, "cost": v.Cost, "capacity": v.Capacity, "state": v.State, "level": v.Level, "pitch": v.Pitch, "city": v.City, "surface": v.Surface, "players": v.Players, "pitchId": v.PitchID, "lat": v.Lat, "lng": v.Lng, "indoor": v.Indoor, "hasPhoto": v.HasPhoto, "organizer": v.Organizer, "deadline": v.Deadline, "approval": v.ApprovalRequired, "instructions": v.ArrivalInstructions})
	}
	send(w, out)
}
