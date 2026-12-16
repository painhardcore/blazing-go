// Package fingerprints compares binary fingerprints.
package fingerprints

import (
	"encoding/binary"
	"math/bits"
)

// Distance counts differing bits. Missing bytes are zero.
// Inputs may overlap. Neither input may be modified.
func Distance(a, b []byte) uint64 {
	var n uint64
	common := min(len(a), len(b))
	i := 0
	for ; i+8 <= common; i += 8 {
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(a[i:i+8]) ^ binary.LittleEndian.Uint64(b[i:i+8])))
	}
	for ; i < common; i++ {
		n += uint64(bits.OnesCount8(a[i] ^ b[i]))
	}
	for _, v := range a[common:] {
		n += uint64(bits.OnesCount8(v))
	}
	for _, v := range b[common:] {
		n += uint64(bits.OnesCount8(v))
	}
	return n
}
