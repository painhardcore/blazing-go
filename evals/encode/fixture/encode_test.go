package eventlog

import "testing"

func TestEncode(t *testing.T) {
	if got := string(Encode([]Event{{-3, 2, 200}})); got != "-3,2,200\n" {
		t.Fatal(got)
	}
}

func BenchmarkEncode(b *testing.B) {
	for _, c := range []struct {
		name  string
		n     int
		small bool
	}{{"batch", 1024, false}, {"single", 1, false}, {"short", 1024, true}} {
		b.Run(c.name, func(b *testing.B) {
			events := make([]Event, c.n)
			for i := range events {
				events[i] = Event{1738000000000 + int64(i), 900000000 + uint64(i), uint16(200 + i%300)}
				if c.small {
					events[i] = Event{int64(i % 10), uint64(i % 10), 1}
				}
			}
			b.ReportAllocs()
			for b.Loop() {
				Encode(events)
			}
		})
	}
}
