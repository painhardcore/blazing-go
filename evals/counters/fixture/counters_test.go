package ingest

import (
	"math/rand"
	"testing"
)

func TestCounters(t *testing.T) {
	var c Counters
	c.Add([]Event{{3, 42}, {7, 22}, {3, 11}})
	got := c.Snapshot()
	if got[3] != 53 || got[7] != 22 {
		t.Fatal(got)
	}
}

func BenchmarkShared(b *testing.B) {
	for _, tc := range []struct {
		name          string
		size, classes int
	}{{"mixed", 4096, 256}, {"hot", 4096, 4}, {"tiny", 4, 256}} {
		b.Run(tc.name, func(b *testing.B) {
			var c Counters
			events := make([]Event, tc.size)
			r := rand.New(rand.NewSource(27))
			var increment uint64
			for i := range events {
				events[i] = Event{byte(r.Intn(tc.classes)), uint32(1 + r.Intn(4096))}
				increment += uint64(events[i].Bytes)
			}
			b.ReportAllocs()
			b.ResetTimer()
			b.RunParallel(func(pb *testing.PB) {
				var prev uint64
				for i := 0; pb.Next(); i++ {
					c.Add(events)
					if i%16 == 0 {
						got := c.Snapshot()
						if got[0] < prev {
							b.Error("counter decreased")
						}
						prev = got[0]
					}
				}
			})
			b.StopTimer()
			var sum uint64
			for _, v := range c.Snapshot() {
				sum += v
			}
			if want := uint64(b.N) * increment; sum != want {
				b.Fatalf("got %d, want %d", sum, want)
			}
		})
	}
}
