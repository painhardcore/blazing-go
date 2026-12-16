// Package ingest maintains per-class byte totals.
package ingest

import "sync"

type Event struct {
	Class byte
	Bytes uint32
}

// Counters has a usable zero value. Do not copy after first use.
// All methods may run concurrently on one instance.
type Counters struct {
	mu     sync.Mutex
	totals map[byte]uint64
}

// Add commits the entire batch atomically. Totals wrap modulo 2^64.
// The caller owns events and may reuse them when Add returns.
func (c *Counters) Add(events []Event) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.totals == nil {
		c.totals = make(map[byte]uint64)
	}
	for _, e := range events {
		c.totals[e.Class] += uint64(e.Bytes)
	}
}

// Snapshot returns a consistent point-in-time copy of all classes.
func (c *Counters) Snapshot() [256]uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out [256]uint64
	for k, v := range c.totals {
		out[k] = v
	}
	return out
}
