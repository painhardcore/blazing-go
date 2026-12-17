// Package records counts physical records in independently stored blocks.
package records

import "bytes"

// Count treats LF as a terminator. A final unterminated record counts too.
// Empty records are significant and the bytes need not be UTF-8.
func Count(block []byte) int {
	if len(block) <= 1 {
		return len(block)
	}
	// The last byte ends a record either way. Each earlier LF ends another.
	return 1 + countLF(block[:len(block)-1])
}

func countLFPortable(block []byte) int {
	return bytes.Count(block, []byte{'\n'})
}

// Total counts records across independent blocks. A record never spans blocks.
func Total(blocks [][]byte) int {
	n := 0
	for _, block := range blocks {
		n += Count(block)
	}
	return n
}
