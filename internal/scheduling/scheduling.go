package scheduling

type Pair struct {
	Round      int
	Home, Away string
}

func RoundRobin(teams []string, double bool) []Pair {
	a := append([]string(nil), teams...)
	if len(a) < 2 {
		return nil
	}
	if len(a)%2 != 0 {
		a = append(a, "")
	}
	var out []Pair
	for r := 0; r < len(a)-1; r++ {
		for i := 0; i < len(a)/2; i++ {
			h, v := a[i], a[len(a)-1-i]
			if h == "" || v == "" {
				continue
			}
			if r%2 == 1 {
				h, v = v, h
			}
			out = append(out, Pair{r + 1, h, v})
			if double {
				out = append(out, Pair{r + len(a), v, h})
			}
		}
		last := a[len(a)-1]
		copy(a[2:], a[1:len(a)-1])
		a[1] = last
	}
	return out
}
