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
		n++
	}
	return n
}

// Total counts records across independent blocks. A record never spans blocks.
// It is Count summed over blocks; short blocks take an inlined byte loop,
// which is faster than a call into bytes.Count for a few bytes.
func Total(blocks [][]byte) int {
	n := 0
	for _, block := range blocks {
		if len(block) >= 32 {
			n += Count(block)
			continue
		}
		if len(block) == 0 {
			continue
		}
		for _, c := range block {
			if c == '\n' {
				n++
			}
		}
		if block[len(block)-1] != '\n' {
			n++
		}
	}
	return n
}
