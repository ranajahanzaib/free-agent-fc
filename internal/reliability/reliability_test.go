package reliability

import (
	"testing"
	"time"
)

func TestCalculate(t *testing.T) {
	now := time.Now()
	s := Calculate([]Record{{"attended", now}, {"no_show", now}, {"excused", now}, {"disputed", now}}, now)
	if s.Percent != 50 || s.Samples != 2 || s.Established {
		t.Fatal(s)
	}
}
