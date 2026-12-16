package eventlog

import (
	"fmt"
	"strings"
)

type Event struct {
	Timestamp int64
	ID        uint64
	Code      uint16
}

// Encode returns a fresh, mutable CSV buffer with one row per event.
// An empty batch yields a non-nil empty slice.
func Encode(events []Event) []byte {
	lines := make([]string, 0, len(events))
	for _, e := range events {
		lines = append(lines, fmt.Sprintf("%d,%d,%d\n", e.Timestamp, e.ID, e.Code))
	}
	return []byte(strings.Join(lines, ""))
}
