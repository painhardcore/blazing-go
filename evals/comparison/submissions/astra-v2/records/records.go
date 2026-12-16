// Package records counts physical records in independently stored blocks.
package records

import "bytes"

// Count treats LF as a terminator. A final unterminated record counts too.
// Empty records are significant and the bytes need not be UTF-8.
func Count(block []byte) int {
	if len(block) == 0 {
		return 0
	}
	// The last byte ends a record whether it is LF or not.
	prefix := block[:len(block)-1]
	if len(prefix) >= 8 {
		return 1 + bytes.Count(prefix, []byte{'\n'})
	}
	// For tiny blocks a short loop saves the call to bytes.Count.
	n := 1
	for _, c := range prefix {
		if c == '\n' {
			n++
		}
	}
	return n
}

// Total counts records across independent blocks. A record never spans blocks.
func Total(blocks [][]byte) int {
	n := 0
	for _, block := range blocks {
		n += Count(block)
	}
	return n
}
