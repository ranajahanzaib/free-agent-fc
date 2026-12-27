package scheduling

import (
	"testing"
	"time"
)

func TestAssignSlots(t *testing.T) {
	now := time.Date(2030, 1, 1, 10, 0, 0, 0, time.UTC)
	slots := []Slot{{"a", "pitch", "ref", now, now.Add(time.Hour)}, {"b", "pitch", "ref", now.Add(time.Hour), now.Add(2 * time.Hour)}}
	pairs := []Pair{{1, "A", "B"}, {2, "A", "C"}}
	b, e := AssignSlots(pairs, slots, nil)
	if e != nil || len(b) != 2 || b[0].Slot.ID != "a" || b[1].Slot.ID != "b" {
		t.Fatal(b, e)
	}
	if _, e = AssignSlots(pairs, slots, slots[:1]); e == nil {
		t.Fatal("expected conflict")
	}
}
