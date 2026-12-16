// Package timeline merges event streams from two collectors.
package timeline

// Event is one observation. ID identifies duplicates across collectors.
type Event struct {
	ID   uint64
	Time int64
}

// Merge returns the union of a and b, without duplicate IDs, ordered by Time
// then ID. The first occurrence of an ID wins.
func Merge(a, b []Event) []Event {
	var out []Event
	for _, list := range [][]Event{a, b} {
		for _, e := range list {
			dup := false
			for _, o := range out {
				if o.ID == e.ID {
					dup = true
					break
				}
			}
			if !dup {
				out = append(out, e)
			}
		}
	}
	for i := range out {
		min := i
		for j := i + 1; j < len(out); j++ {
			if out[j].Time < out[min].Time || (out[j].Time == out[min].Time && out[j].ID < out[min].ID) {
				min = j
			}
		}
		out[i], out[min] = out[min], out[i]
	}
	return out
}
