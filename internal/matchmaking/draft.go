package matchmaking

import (
	"math/rand"
	"sort"
)

type Player struct {
	ID        string
	Skill     int
	Positions []string
	Secondary []string
	Keeper    bool
}
type Assignment struct {
	Player   string `json:"player"`
	Team     int    `json:"team"`
	Position string `json:"position"`
}

func Draft(players []Player, seed int64) []Assignment {
	p := append([]Player(nil), players...)
	rng := rand.New(rand.NewSource(seed))
	rng.Shuffle(len(p), func(i, j int) { p[i], p[j] = p[j], p[i] })
	sort.SliceStable(p, func(i, j int) bool { return p[i].Skill > p[j].Skill })
	slots := []string{"GK", "DEF", "DEF", "MID", "MID", "FWD", "FWD"}
	used := make([]bool, len(p))
	sums := [2]int{}
	counts := [2]int{}
	var out []Assignment
	for _, pos := range slots {
		first := 0
		if sums[1] < sums[0] {
			first = 1
		}
		for step := 0; step < 2; step++ {
			t := (first + step) % 2
			best, score := -1, -100000
			for i, v := range p {
				if used[i] {
					continue
				}
				s := -v.Skill * abs((sums[t]+v.Skill)*2-(sums[0]+sums[1]+v.Skill))
				for _, q := range v.Positions {
					if q == pos {
						s += 20
					}
				}
				if pos == "GK" && v.Keeper {
					s += 40
				}
				if s > score {
					best, score = i, s
				}
			}
			if best >= 0 {
				v := p[best]
				used[best] = true
				sums[t] += v.Skill
				counts[t]++
				out = append(out, Assignment{v.ID, t, pos})
			}
		}
	}
	return out
}
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
