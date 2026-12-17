// Package records counts physical records in independently stored blocks.
package records

import "bytes"

// Count treats LF as a terminator. A final unterminated record counts too.
// Empty records are significant and the bytes need not be UTF-8.
func Count(block []byte) int {
	if len(block) == 0 {
		return 0
	}
	n := bytes.Count(block, []byte{'\n'})
	if block[len(block)-1] != '\n' {
		n++ // final unterminated record
	}
	return n
}

// Total counts records across independent blocks. A record never spans blocks.
func Total(blocks [][]byte) int {
	n := 0
	for _, block := range blocks {
		// Count, inlined by hand: the compiler won't inline it, and the extra
		// call is ~10% of the time when blocks are tiny.
		if len(block) == 0 {
			continue
		}
		n += bytes.Count(block, []byte{'\n'})
		if block[len(block)-1] != '\n' {
			n++
		}
	}
	return n
}
