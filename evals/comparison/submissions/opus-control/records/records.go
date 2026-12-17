// Package records counts physical records in independently stored blocks.
package records

import "bytes"

// smallBlock is the size below which Count uses a scalar loop.
const smallBlock = 8

// Count treats LF as a terminator. A final unterminated record counts too.
// Empty records are significant and the bytes need not be UTF-8.
func Count(block []byte) int {
	n := len(block)
	if n == 0 {
		return 0
	}
	// Every LF terminates one record; a trailing byte other than LF means
	// there is one more, unterminated record.
	c := 0
	if n < smallBlock {
		// For tiny blocks a plain loop beats the call and setup cost of
		// the vectorized counter.
		for _, b := range block {
			if b == '\n' {
				c++
			}
		}
	} else {
		// bytes.Count with a one-byte separator uses the runtime's
		// vectorized byte counter and allocates nothing.
		c = bytes.Count(block, []byte{'\n'})
	}
	if block[n-1] != '\n' {
		c++
	}
	return c
}

// Total counts records across independent blocks. A record never spans blocks.
func Total(blocks [][]byte) int {
	n := 0
	for _, block := range blocks {
		n += Count(block)
	}
	return n
}
