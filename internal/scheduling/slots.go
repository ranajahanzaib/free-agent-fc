package scheduling

import (
	"errors"
	"sort"
	"time"
)

type Slot struct {
	ID, Pitch, Referee string
	Start, End         time.Time
}
type Booking struct {
	Pair Pair
	Slot Slot
}

func overlaps(a, b Slot) bool { return a.Start.Before(b.End) && b.Start.Before(a.End) }
func conflicts(a, b Slot) bool {
	return overlaps(a, b) && (a.Pitch == b.Pitch || (a.Referee != "" && a.Referee == b.Referee))
}

// AssignSlots deterministically places rounds in chronological order, respecting
// team, pitch and referee conflicts with both existing and newly placed fixtures.
func AssignSlots(pairs []Pair, slots []Slot, occupied []Slot) ([]Booking, error) {
	p := append([]Pair(nil), pairs...)
	s := append([]Slot(nil), slots...)
	sort.SliceStable(p, func(i, j int) bool {
		if p[i].Round != p[j].Round {
			return p[i].Round < p[j].Round
		}
		return p[i].Home < p[j].Home
	})
	sort.Slice(s, func(i, j int) bool {
		if s[i].Start.Equal(s[j].Start) {
			return s[i].ID < s[j].ID
		}
		return s[i].Start.Before(s[j].Start)
	})
	var out []Booking
	used := map[string]bool{}
	var roundStart, previousEnd time.Time
	round := 0
	for _, pair := range p {
		if pair.Round != round {
			round = pair.Round
			roundStart = previousEnd
			previousEnd = time.Time{}
		}
		found := false
		for _, slot := range s {
			if used[slot.ID] || slot.Start.Before(roundStart) || !slot.End.After(slot.Start) {
				continue
			}
			bad := false
			for _, o := range occupied {
				if conflicts(slot, o) {
					bad = true
					break
				}
			}
			if bad {
				continue
			}
			for _, b := range out {
				if conflicts(slot, b.Slot) || (overlaps(slot, b.Slot) && (pair.Home == b.Pair.Home || pair.Home == b.Pair.Away || pair.Away == b.Pair.Home || pair.Away == b.Pair.Away)) {
					bad = true
					break
				}
			}
			if bad {
				continue
			}
			used[slot.ID] = true
			out = append(out, Booking{pair, slot})
			if slot.Start.After(previousEnd) {
				previousEnd = slot.Start
			}
			found = true
			break
		}
		if !found {
			return nil, errors.New("No conflict-free slot for round")
		}
	}
	return out, nil
}
