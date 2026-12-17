// Package fingerprints compares binary fingerprints.
package fingerprints

import (
	"encoding/binary"
	"math/bits"
)

// Distance counts differing bits. Missing bytes are zero.
// Inputs may overlap. Neither input may be modified.
func Distance(a, b []byte) uint64 {
	common := min(len(a), len(b))
	var n uint64
	i := 0
	// Count machine-sized chunks to reduce loop overhead for larger inputs.
	for ; i+8 <= common; i += 8 {
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(a[i:i+8]) ^ binary.LittleEndian.Uint64(b[i:i+8])))
	}
	for ; i < common; i++ {
		n += uint64(bits.OnesCount8(a[i] ^ b[i]))
	}
	for ; i < len(a); i++ {
		n += uint64(bits.OnesCount8(a[i]))
	}
	for ; i < len(b); i++ {
		n += uint64(bits.OnesCount8(b[i]))
	}
	return n
}
