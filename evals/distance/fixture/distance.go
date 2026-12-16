// Package fingerprints compares binary fingerprints.
package fingerprints

import "math/bits"

// Distance counts differing bits. Missing bytes are zero.
// Inputs may overlap. Neither input may be modified.
func Distance(a, b []byte) uint64 {
	mask := make([]byte, max(len(a), len(b)))
	copy(mask, a)
	for i, v := range b {
		mask[i] ^= v
	}
	var n uint64
	for _, v := range mask {
		n += uint64(bits.OnesCount8(v))
	}
	return n
}
