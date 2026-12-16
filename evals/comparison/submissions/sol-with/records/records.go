// Package records counts physical records in independently stored blocks.
package records

import "bytes"

// Count treats LF as a terminator. A final unterminated record counts too.
// Empty records are significant and the bytes need not be UTF-8.
func Count(block []byte) int {
	if len(block) == 0 {
		return 0
	}
	// The first record exists for any nonempty block. Each LF before
	// the last byte starts another record.
	block = block[:len(block)-1]
	n := 1
	if len(block) <= 16 {
		for _, v := range block {
			if v == '\n' {
				n++
			}
		}
	} else {
		n += bytes.Count(block, []byte{'\n'})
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
