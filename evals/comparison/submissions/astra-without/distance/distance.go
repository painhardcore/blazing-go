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
	// Compare the shared prefix four words at a time to amortize loop overhead.
	var n uint64
	i := 0
	for ; i <= len(b)-32; i += 32 {
		x, y := a[i:i+32], b[i:i+32]
		n += diff64(x, y)
		n += diff64(x[8:], y[8:])
		n += diff64(x[16:], y[16:])
		n += diff64(x[24:], y[24:])
	}
	for ; i <= len(b)-8; i += 8 {
		n += diff64(a[i:], b[i:])
	}
	if i <= len(b)-4 {
		n += uint64(bits.OnesCount32(binary.LittleEndian.Uint32(a[i:]) ^ binary.LittleEndian.Uint32(b[i:])))
		i += 4
	}
	for ; i < len(b); i++ {
		n += uint64(bits.OnesCount8(a[i] ^ b[i]))
	}
	// The remaining bytes in a are compared with zero.
	for ; i <= len(a)-32; i += 32 {
		x := a[i : i+32]
		n += count64(x)
		n += count64(x[8:])
		n += count64(x[16:])
		n += count64(x[24:])
	}
	for ; i <= len(a)-8; i += 8 {
		n += count64(a[i:])
	}
	for ; i < len(a); i++ {
		n += uint64(bits.OnesCount8(a[i]))
	}
	return n
}

func diff64(a, b []byte) uint64 {
	return uint64(bits.OnesCount64(binary.LittleEndian.Uint64(a) ^ binary.LittleEndian.Uint64(b)))
}

func count64(a []byte) uint64 {
	return uint64(bits.OnesCount64(binary.LittleEndian.Uint64(a)))
}
