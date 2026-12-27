package billing

import "errors"

func Split(total int64, count int) ([]int64, error) {
	if total < 0 || count <= 0 {
		return nil, errors.New("invalid split")
	}
	out := make([]int64, count)
	for i := range out {
		out[i] = total / int64(count)
		if int64(i) < total%int64(count) {
			out[i]++
		}
	}
	return out, nil
}
