// Package records counts physical records in independently stored blocks.
package records

import "bytes"

// Count treats LF as a terminator. A final unterminated record counts too.
// Empty records are significant and the bytes need not be UTF-8.
func Count(block []byte) int {
	if len(block) == 0 {
		return 0
	}
	return bytes.Count(block, []byte{'\n'}) + boolInt(block[len(block)-1] != '\n')
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

// Total counts records across independent blocks. A record never spans blocks.
func Total(blocks [][]byte) int {
	n := 0
	for _, block := range blocks {
		n += Count(block)
	}
	return n
}
