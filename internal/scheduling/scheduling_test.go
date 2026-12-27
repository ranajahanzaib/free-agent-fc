package scheduling

import "testing"

func TestRoundRobin(t *testing.T) {
	p := RoundRobin([]string{"a", "b", "c", "d", "e"}, true)
	if len(p) != 20 {
		t.Fatal(len(p))
	}
	seen := map[string]bool{}
	for _, x := range p {
		k := x.Home + x.Away
		if seen[k] || x.Home == x.Away {
			t.Fatal(x)
		}
		seen[k] = true
	}
}
