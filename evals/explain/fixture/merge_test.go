package timeline

import (
	"fmt"
	"math/rand"
	"testing"
)

func TestMerge(t *testing.T) {
	got := Merge([]Event{{1, 5}, {2, 1}}, []Event{{1, 9}, {3, 1}})
	want := []Event{{2, 1}, {3, 1}, {1, 5}}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func gen(n int, seed int64) []Event {
	r := rand.New(rand.NewSource(seed))
	out := make([]Event, n)
	for i := range out {
		out[i] = Event{uint64(r.Intn(2 * n)), r.Int63n(1 << 40)}
	}
	return out
}

// Production merges two lists of about 100,000 events each.
func BenchmarkMerge(b *testing.B) {
	for _, n := range []int{100_000} {
		a, c := gen(n, 1), gen(n, 2)
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			for b.Loop() {
				Merge(a, c)
			}
		})
	}
}
