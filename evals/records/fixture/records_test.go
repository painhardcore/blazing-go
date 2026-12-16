package records

import (
	"bytes"
	"testing"
)

func TestTotal(t *testing.T) {
	blocks := [][]byte{nil, {}, []byte("one"), []byte("\n\ntwo\n"), []byte("three\nfour")}
	if n := Total(blocks); n != 6 {
		t.Fatalf("got %d, want 6", n)
	}
}

func BenchmarkTotal(b *testing.B) {
	const size = 1 << 20
	row := []byte("2026-03-17T19:28:07Z shard=28 req=468a status=204 latency_us=92\n")
	payload := bytes.Repeat(row, size/len(row)+1)[:size]
	var blocks [][]byte
	for len(payload) > 0 {
		n := min(32749, len(payload))
		blocks = append(blocks, payload[:n:n])
		payload = payload[n:]
	}
	b.SetBytes(size)
	b.ReportAllocs()
	for b.Loop() {
		Total(blocks)
	}
}
