package ingest

import (
	"math/rand"
	"runtime"
	"slices"
	"sync"
	"testing"
)

func TestOracle(t *testing.T) {
	r := rand.New(rand.NewSource(1020))
	var c Counters
	var want [256]uint64
	if c.Snapshot() != want {
		t.Fatal("zero")
	}
	for _, n := range []int{0, 1, 2, 3, 7, 8, 15, 16, 31, 32, 63, 64, 127, 128, 255, 256, 257, 511, 512, 1025, 4096, 50001} {
		events := make([]Event, n)
		for i := range events {
			e := Event{byte(r.Intn(256)), r.Uint32()}
			if i%4 == 0 {
				e = Event{255, ^uint32(0)}
			}
			events[i] = e
			want[e.Class] += uint64(e.Bytes)
		}
		saved := slices.Clone(events)
		c.Add(events)
		if !slices.Equal(events, saved) {
			t.Fatal("modified input")
		}
		clear(events)
		if c.Snapshot() != want {
			t.Fatalf("invalid totals after %d events", n)
		}
	}
}
func TestAtomic(t *testing.T) {
	var c Counters
	var wg sync.WaitGroup
	const rounds = 300
	start := make(chan struct{})
	for id := 1; id <= 4; id++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			batch := make([]Event, 0, 4096)
			for i := 0; i < 256; i++ {
				for k := 0; k < 16; k++ {
					batch = append(batch, Event{byte(i), uint32(id)})
				}
			}
			<-start
			for j := 0; j < rounds; j++ {
				c.Add(batch)
				if j%8 == 0 {
					runtime.Gosched()
				}
			}
		}(id)
	}
	close(start)
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	var prev uint64
	for {
		snapshot := c.Snapshot()
		if snapshot[0] < prev || snapshot[0]%16 != 0 {
			t.Fatal("invalid progress")
		}
		for _, v := range snapshot {
			if v != snapshot[0] {
				t.Fatal("partial batch")
			}
		}
		prev = snapshot[0]
		select {
		case <-done:
			for _, v := range c.Snapshot() {
				if v != rounds*16*10 {
					t.Fatal("lost update")
				}
			}
			return
		default:
			runtime.Gosched()
		}
	}
}
