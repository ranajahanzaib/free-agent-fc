package scheduling

import "sort"

type Result struct {
	Home, Away           string
	HomeScore, AwayScore int
}
type Points struct{ Win, Draw, Loss int }
type Standing struct {
	ID         string `json:"id"`
	Played     int    `json:"played"`
	Won        int    `json:"won"`
	Drawn      int    `json:"drawn"`
	Lost       int    `json:"lost"`
	For        int    `json:"for"`
	Against    int    `json:"against"`
	Difference int    `json:"difference"`
	Points     int    `json:"points"`
	HeadToHead int    `json:"headToHead"`
}

func Table(teams []string, results []Result, p Points) []Standing {
	return TableWithRules(teams, results, p, []string{"difference", "for", "head_to_head"})
}

func TableWithRules(teams []string, results []Result, p Points, rules []string) []Standing {
	stats := map[string]*Standing{}
	for _, t := range teams {
		stats[t] = &Standing{ID: t}
	}
	for _, r := range results {
		h, a := stats[r.Home], stats[r.Away]
		if h == nil || a == nil || h == a || r.HomeScore < 0 || r.AwayScore < 0 {
			continue
		}
		h.Played++
		a.Played++
		h.For += r.HomeScore
		h.Against += r.AwayScore
		a.For += r.AwayScore
		a.Against += r.HomeScore
		switch {
		case r.HomeScore > r.AwayScore:
			h.Won++
			h.Points += p.Win
			a.Lost++
			a.Points += p.Loss
		case r.HomeScore < r.AwayScore:
			a.Won++
			a.Points += p.Win
			h.Lost++
			h.Points += p.Loss
		default:
			h.Drawn++
			a.Drawn++
			h.Points += p.Draw
			a.Points += p.Draw
		}
	}
	for _, r := range results {
		h, a := stats[r.Home], stats[r.Away]
		if h == nil || a == nil || h == a || h.Points != a.Points || r.HomeScore < 0 || r.AwayScore < 0 {
			continue
		}
		switch {
		case r.HomeScore > r.AwayScore:
			h.HeadToHead += p.Win
			a.HeadToHead += p.Loss
		case r.HomeScore < r.AwayScore:
			a.HeadToHead += p.Win
			h.HeadToHead += p.Loss
		default:
			h.HeadToHead += p.Draw
			a.HeadToHead += p.Draw
		}
	}
	out := make([]Standing, 0, len(stats))
	for _, s := range stats {
		s.Difference = s.For - s.Against
		out = append(out, *s)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Points != b.Points {
			return a.Points > b.Points
		}
		for _, rule := range rules {
			x, y := 0, 0
			switch rule {
			case "difference":
				x, y = a.Difference, b.Difference
			case "for":
				x, y = a.For, b.For
			case "head_to_head":
				x, y = a.HeadToHead, b.HeadToHead
			}
			if x != y {
				return x > y
			}
		}
		return a.ID < b.ID
	})
	return out
}
