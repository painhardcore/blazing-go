// Package fingerprints compares binary fingerprints.
package fingerprints

import (
	"encoding/binary"
	"math/bits"
)

// Distance counts differing bits. Missing bytes are zero.
// Inputs may overlap. Neither input may be modified.
func Distance(a, b []byte) uint64 {
	if len(a) < len(b) {
		a, b = b, a
	}
	var n uint64
	for len(b) >= 32 {
		_ = a[31] // Check once for all four words.
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(a[0:]) ^ binary.LittleEndian.Uint64(b[0:])))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(a[8:]) ^ binary.LittleEndian.Uint64(b[8:])))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(a[16:]) ^ binary.LittleEndian.Uint64(b[16:])))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(a[24:]) ^ binary.LittleEndian.Uint64(b[24:])))
		a = a[32:]
		b = b[32:]
	}
	for len(b) >= 8 {
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(a) ^ binary.LittleEndian.Uint64(b)))
		a, b = a[8:], b[8:]
	}
	for i, x := range b {
		n += uint64(bits.OnesCount8(a[i] ^ x))
	}

	// Missing bytes in b are zero, so count the rest of a directly.
	a = a[len(b):]
	for len(a) >= 32 {
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(a[0:])))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(a[8:])))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(a[16:])))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(a[24:])))
		a = a[32:]
	}
	for len(a) >= 8 {
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(a)))
		a = a[8:]
	}
	for _, x := range a {
		n += uint64(bits.OnesCount8(x))
	}
	return n
}
