package reliability

import "time"

type Record struct {
	Status string
	Date   time.Time
}
type Score struct {
	Percent     float64
	Samples     int
	Established bool
}

func Calculate(records []Record, now time.Time) Score {
	var good, total float64
	n := 0
	for _, r := range records {
		value := 0.0
		switch r.Status {
		case "attended":
			value = 1
		case "late":
			value = .75
		case "late_cancel", "no_show":
		default:
			continue
		}
		age := now.Sub(r.Date).Hours() / 24
		if age < 0 {
			continue
		}
		weight := 1 / (1 + age/90)
		good += value * weight
		total += weight
		n++
	}
	s := Score{Samples: n, Established: n >= 5}
	if total > 0 {
		s.Percent = 100 * good / total
	}
	return s
}
