package fingerprints

import (
	"math/rand"
	"testing"
)

func TestDistance(t *testing.T) {
	if got := Distance([]byte{0xff, 3}, []byte{1}); got != 9 {
		t.Fatalf("got %d, want 9", got)
	}
	if Distance(nil, nil) != 0 {
		t.Fatal("empty")
	}
}

func BenchmarkDistance(b *testing.B) {
	for _, tc := range []struct {
		name string
		x, y int
	}{{"tiny", 13, 13}, {"page", 4096, 4096}, {"uneven", 65539, 8191}, {"stream", 32 << 20, 32 << 20}} {
		b.Run(tc.name, func(b *testing.B) {
			r := rand.New(rand.NewSource(24))
			a, c := make([]byte, tc.x+1), make([]byte, tc.y+3)
			r.Read(a)
			r.Read(c)
			b.SetBytes(int64(tc.x + tc.y))
			b.ReportAllocs()
			for b.Loop() {
				Distance(a[1:], c[3:])
			}
		})
	}
}
