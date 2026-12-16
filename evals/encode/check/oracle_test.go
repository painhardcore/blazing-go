package eventlog

import (
	"bytes"
	"fmt"
	"math/rand"
	"slices"
	"testing"
)

func TestOracle(t *testing.T) {
	r := rand.New(rand.NewSource(794))
	for _, n := range []int{0, 1, 2, 3, 7, 31, 255, 1024, 4097} {
		var events []Event
		var ref bytes.Buffer
		for i := 0; i < n; i++ {
			e := Event{int64(r.Uint64()), r.Uint64(), uint16(r.Uint32())}
			if i%7 == 0 {
				e = Event{-1 << 63, ^uint64(0), 65535}
			}
			if i%11 == 1 {
				e = Event{}
			}
			events = append(events, e)
			fmt.Fprintf(&ref, "%d,%d,%d\n", e.Timestamp, e.ID, e.Code)
		}
		saved := slices.Clone(events)
		a := Encode(events)
		b := Encode(events)
		if a == nil || b == nil || !bytes.Equal(a, ref.Bytes()) || !bytes.Equal(b, ref.Bytes()) || !slices.Equal(saved, events) {
			t.Fatalf("invalid result or mutation at %d", n)
		}
		if len(a) > 0 {
			a[0] ^= 255
			if !bytes.Equal(b, ref.Bytes()) {
				t.Fatal("shared storage")
			}
		}
	}
}
