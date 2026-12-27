package matchmaking

import (
	"reflect"
	"testing"
)

func TestConstrainedBuild(t *testing.T) {
	var players []Player
	for i := 0; i < 14; i++ {
		players = append(players, Player{ID: string(rune('A' + i)), Skill: 1 + i%5, Positions: []string{"MID"}, Keeper: i < 2})
	}
	opt := Options{Seed: 42, Locked: []Assignment{{"A", 0, "GK"}}, Groups: [][]string{{"A", "C"}}}
	a := Build(players, opt)
	if !reflect.DeepEqual(a, Build(players, opt)) {
		t.Fatal("not deterministic")
	}
	if len(a.Assignments) != 14 || a.Evaluation.GroupSplits != 0 {
		t.Fatal(a)
	}
	teams := map[string]int{}
	for _, v := range a.Assignments {
		teams[v.Player] = v.Team
	}
	if teams["A"] != 0 || teams["C"] != 0 {
		t.Fatal(a)
	}
}
