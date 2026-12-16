package records

import (
	"bytes"
	"math/rand"
	"testing"
)

func TestOracle(t *testing.T) {
	r := rand.New(rand.NewSource(42))
	check := func(b []byte) {
		t.Helper()
		saved := bytes.Clone(b)
		want := 0
		for i, v := range b {
			if v == '\n' || i == len(b)-1 {
				want++
			}
		}
		if got := Total([][]byte{nil, b, {'x'}, {'\n', '\n'}, b}); got != 2*want+3 || !bytes.Equal(b, saved) {
			t.Fatalf("Total length %d: got %d, want %d, mutated=%v", len(b), got, 2*want+3, !bytes.Equal(b, saved))
		}
		if got := Count(b); got != want || !bytes.Equal(b, saved) {
			t.Fatalf("length %d: got %d, want %d, mutated=%v", len(b), got, want, !bytes.Equal(b, saved))
		}
	}
	check(nil)
	for _, n := range []int{0, 1, 2, 7, 15, 16, 17, 31, 32, 33, 63, 64, 65, 4095, 4096, 4097, 1048577} {
		for _, v := range []byte{0, '\n', '\r', 0xff} {
			check(bytes.Repeat([]byte{v}, n))
		}
	}
	for i := 0; i < 2048; i++ {
		b := make([]byte, r.Intn(4096)+1)
		r.Read(b)
		check(b[1:])
	}
}
