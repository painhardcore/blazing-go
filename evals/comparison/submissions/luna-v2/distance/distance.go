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
	if common < 16 {
		for i := 0; i < common; i++ {
			n += uint64(bits.OnesCount8(a[i] ^ b[i]))
		}
	} else {
		var n0, n1 uint64
		i := 0
		for ; i+16 <= common; i += 16 {
			n0 += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(a[i:i+8]) ^ binary.LittleEndian.Uint64(b[i:i+8])))
			n1 += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(a[i+8:i+16]) ^ binary.LittleEndian.Uint64(b[i+8:i+16])))
		}
		for ; i+8 <= common; i += 8 {
			n0 += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(a[i:i+8]) ^ binary.LittleEndian.Uint64(b[i:i+8])))
		}
		n = n0 + n1
		for ; i < common; i++ {
			n += uint64(bits.OnesCount8(a[i] ^ b[i]))
		}
	}
	if len(a) == len(b) {
		return n
	}
	n += countBytes(a[common:]) + countBytes(b[common:])
	return n
}

func countBytes(p []byte) uint64 {
	var n uint64
	i := 0
	for ; i+8 <= len(p); i += 8 {
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(p[i : i+8])))
	}
	for ; i < len(p); i++ {
		n += uint64(bits.OnesCount8(p[i]))
	}
	return n
}
