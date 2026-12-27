package matchmaking

import (
	"fmt"
	"math/rand"
	"sort"
)

type Options struct {
	Seed      int64
	Formation []string
	Locked    []Assignment
	Groups    [][]string
}
type Evaluation struct {
	SkillGap       int `json:"skillGap"`
	PositionMisses int `json:"positionMisses"`
	GroupSplits    int `json:"groupSplits"`
	Score          int `json:"score"`
}
type Result struct {
	Assignments []Assignment `json:"assignments"`
	Bench       []string     `json:"bench"`
	Warnings    []string     `json:"warnings"`
	Evaluation  Evaluation   `json:"evaluation"`
}

func Build(players []Player, opt Options) Result {
	result := Result{Assignments: []Assignment{}, Bench: []string{}, Warnings: []string{}}
	formation := opt.Formation
	if len(formation) == 0 {
		formation = []string{"GK", "DEF", "DEF", "MID", "MID", "FWD", "FWD"}
	}
	if len(formation) != 7 {
		result.Warnings = append(result.Warnings, "Formation must contain seven positions")
		return result
	}
	for _, p := range formation {
		if p != "GK" && p != "DEF" && p != "MID" && p != "FWD" {
			result.Warnings = append(result.Warnings, "Invalid formation position")
			return result
		}
	}
	p := append([]Player(nil), players...)
	sort.Slice(p, func(i, j int) bool { return p[i].ID < p[j].ID })
	rng := rand.New(rand.NewSource(opt.Seed))
	rng.Shuffle(len(p), func(i, j int) { p[i], p[j] = p[j], p[i] })
	byID := map[string]Player{}
	for _, v := range p {
		byID[v.ID] = v
	}
	groups := map[string][]int{}
	for i, g := range opt.Groups {
		for _, id := range g {
			groups[id] = append(groups[id], i)
		}
	}
	groupTeam := map[int]int{}
	used := map[string]bool{}
	locked := map[string]bool{}
	slots := [2]map[string]int{map[string]int{}, map[string]int{}}
	for _, pos := range formation {
		slots[0][pos]++
		slots[1][pos]++
	}
	assign := func(a Assignment) bool {
		if a.Team < 0 || a.Team > 1 || used[a.Player] || slots[a.Team][a.Position] <= 0 {
			return false
		}
		if _, ok := byID[a.Player]; !ok {
			return false
		}
		for _, g := range groups[a.Player] {
			if t, ok := groupTeam[g]; ok && t != a.Team {
				return false
			}
		}
		for _, g := range groups[a.Player] {
			groupTeam[g] = a.Team
		}
		used[a.Player] = true
		slots[a.Team][a.Position]--
		result.Assignments = append(result.Assignments, a)
		return true
	}
	for _, a := range opt.Locked {
		if !assign(a) {
			result.Warnings = append(result.Warnings, "Locked assignments conflict")
			return result
		}
		locked[a.Player] = true
	}
	scorePlayer := func(v Player, pos string) int {
		if pos == "GK" && v.Keeper {
			return 0
		}
		for _, q := range v.Positions {
			if q == pos {
				return 0
			}
		}
		for _, q := range v.Secondary {
			if q == pos {
				return 1
			}
		}
		return 3
	}
	for _, pos := range formation {
		for team := 0; team < 2; team++ {
			if slots[team][pos] == 0 {
				continue
			}
			best := -1
			bestCost := int(^uint(0) >> 1)
			sums := [2]int{}
			for _, a := range result.Assignments {
				sums[a.Team] += byID[a.Player].Skill
			}
			for i, v := range p {
				if used[v.ID] {
					continue
				}
				ok := true
				for _, g := range groups[v.ID] {
					if t, exists := groupTeam[g]; exists && t != team {
						ok = false
					}
				}
				if !ok {
					continue
				}
				next := sums
				next[team] += v.Skill
				cost := scorePlayer(v, pos)*12 + abs(next[0]-next[1])
				if pos == "GK" && !v.Keeper {
					cost += 20
				}
				if cost < bestCost {
					best, bestCost = i, cost
				}
			}
			if best >= 0 {
				assign(Assignment{p[best].ID, team, pos})
			}
		}
	}
	// Improve skill and compatibility by exchanging unlocked starters while
	// preserving all group constraints and the formation.
	evaluate := func(a []Assignment) Evaluation {
		sums := [2]int{}
		miss := 0
		gt := map[int]int{}
		splits := 0
		for _, x := range a {
			v := byID[x.Player]
			sums[x.Team] += v.Skill
			miss += scorePlayer(v, x.Position)
			if x.Position == "GK" && !v.Keeper {
				miss += 2
			}
			for _, g := range groups[x.Player] {
				if t, ok := gt[g]; ok && t != x.Team {
					splits++
				} else {
					gt[g] = x.Team
				}
			}
		}
		gap := abs(sums[0] - sums[1])
		return Evaluation{gap, miss, splits, gap + miss*12 + splits*1000}
	}
	for pass := 0; pass < 20; pass++ {
		improved := false
		for i := range result.Assignments {
			for j := i + 1; j < len(result.Assignments); j++ {
				a, b := result.Assignments[i], result.Assignments[j]
				if locked[a.Player] || locked[b.Player] {
					continue
				}
				before := evaluate(result.Assignments).Score
				result.Assignments[i].Player, result.Assignments[j].Player = b.Player, a.Player
				after := evaluate(result.Assignments)
				if after.Score < before && after.GroupSplits == 0 {
					improved = true
				} else {
					result.Assignments[i], result.Assignments[j] = a, b
				}
			}
		}
		if !improved {
			break
		}
	}
	result.Evaluation = evaluate(result.Assignments)
	for _, v := range p {
		if !used[v.ID] {
			result.Bench = append(result.Bench, v.ID)
		}
	}
	if len(result.Assignments) < 14 {
		result.Warnings = append(result.Warnings, fmt.Sprintf("%d starting positions remain vacant", 14-len(result.Assignments)))
	}
	if result.Evaluation.PositionMisses > 0 {
		result.Warnings = append(result.Warnings, "Some players are outside their preferred positions")
	}
	return result
}
