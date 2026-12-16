package fingerprints

import (
	"bytes"
	"math/bits"
	"math/rand"
	"testing"
)

func TestOracle(t *testing.T) {
	r := rand.New(rand.NewSource(329))
	check := func(a, b []byte) {
		t.Helper()
		a0, b0 := bytes.Clone(a), bytes.Clone(b)
		var want uint64
		for i := 0; i < max(len(a), len(b)); i++ {
			var v byte
			if i < len(a) {
				v = a[i]
			}
			if i < len(b) {
				v ^= b[i]
			}
			want += uint64(bits.OnesCount8(v))
		}
		for _, got := range []uint64{Distance(a, b), Distance(b, a)} {
			if got != want || !bytes.Equal(a, a0) || !bytes.Equal(b, b0) {
				t.Fatalf("invalid result or mutation: %d,%d, got %d want %d", len(a), len(b), got, want)
			}
		}
	}
	check(nil, nil)
	for i := 0; i < 260; i++ {
		buf := make([]byte, i+32)
		r.Read(buf)
		check(nil, buf[:i])
		for j := 0; j < 16; j++ {
			check(buf[:i:i], buf[j:i+j:i+j])
			check(buf[:i], buf[9:9+j])
		}
	}
	for i := 0; i < 600; i++ {
		a, b := make([]byte, r.Intn(66000)), make([]byte, r.Intn(66000))
		r.Read(a)
		r.Read(b)
		check(a, b)
	}
	check(bytes.Repeat([]byte{255}, 1048581), nil)
}
