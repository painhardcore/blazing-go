// Package records counts physical records in independently stored blocks.
package records

import "bytes"

var lf = []byte{'\n'}

// Count treats LF as a terminator. A final unterminated record counts too.
// Empty records are significant and the bytes need not be UTF-8.
func Count(block []byte) int {
	if len(block) == 0 {
		return 0
	}
	var n int
	if len(block) <= 16 {
		for _, c := range block {
			if c == '\n' {
				n++
			}
		}
	} else {
		n = bytes.Count(block, lf)
	}
	if block[len(block)-1] != '\n' {
		n++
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
