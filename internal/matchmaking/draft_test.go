package matchmaking

import (
	"reflect"
	"testing"
)

func TestDraft(t *testing.T) {
	var p []Player
	for i := 0; i < 18; i++ {
		p = append(p, Player{ID: string(rune('a' + i)), Skill: 1 + i%5, Positions: []string{"MID"}, Keeper: i < 2})
	}
	a := Draft(p, 42)
	if !reflect.DeepEqual(a, Draft(p, 42)) {
		t.Fatal("not deterministic")
	}
	if len(a) != 14 {
		t.Fatalf("got %d", len(a))
	}
	seen := map[string]bool{}
	counts := [2]int{}
	for _, x := range a {
		if seen[x.Player] {
			t.Fatal("duplicate")
		}
		seen[x.Player] = true
		counts[x.Team]++
	}
	if counts != [2]int{7, 7} {
		t.Fatal(counts)
	}
}
