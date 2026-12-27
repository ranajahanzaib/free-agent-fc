package scheduling

import "testing"

func TestHeadToHeadPriority(t *testing.T) {
	results := []Result{{"A", "B", 5, 0}, {"B", "C", 1, 0}, {"C", "A", 1, 0}, {"A", "D", 5, 0}, {"C", "D", 1, 0}}
	table := TableWithRules([]string{"A", "B", "C", "D"}, results, Points{Win: 3, Draw: 1}, []string{"head_to_head", "difference", "for"})
	if table[0].ID != "C" || table[1].ID != "A" {
		t.Fatal(table)
	}
}

func TestTable(t *testing.T) {
	v := Table([]string{"A", "B", "C"}, []Result{{"A", "B", 3, 1}, {"B", "C", 0, 0}}, Points{3, 1, 0})
	if len(v) != 3 || v[0].ID != "A" || v[0].Points != 3 || v[1].ID != "C" || v[2].Played != 2 {
		t.Fatal(v)
	}
}
