//go:build !purego && !race && !msan && !asan

package records

import "bytes"

var avx2Available = hasAVX2()

func hasAVX2() bool

// countLFAVX2 requires a nonempty slice whose length is a multiple of 128.
//
//go:noescape
func countLFAVX2(block []byte) int

func countLF(block []byte) int {
	// Use the vector loop once there is enough work to amortize its setup.
	if len(block) >= 1024 && avx2Available {
		end := len(block) &^ 127
		n := countLFAVX2(block[:end])
		if end < len(block) {
			n += bytes.Count(block[end:], []byte{'\n'})
		}
		return n
	}
	return bytes.Count(block, []byte{'\n'})
}
