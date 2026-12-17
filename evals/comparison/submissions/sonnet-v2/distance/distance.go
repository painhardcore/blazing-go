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
	// len(a) >= len(b); bytes of a beyond len(b) are compared with zero.
	long := a[len(b):]
	a = a[:len(b)]
	var n int

	for len(b) >= 32 {
		x := a[:32:32]
		y := b[:32:32]
		n += bits.OnesCount64(binary.LittleEndian.Uint64(x)^binary.LittleEndian.Uint64(y)) +
			bits.OnesCount64(binary.LittleEndian.Uint64(x[8:])^binary.LittleEndian.Uint64(y[8:])) +
			bits.OnesCount64(binary.LittleEndian.Uint64(x[16:])^binary.LittleEndian.Uint64(y[16:])) +
			bits.OnesCount64(binary.LittleEndian.Uint64(x[24:])^binary.LittleEndian.Uint64(y[24:]))
		a, b = a[32:], b[32:]
	}
	for len(b) >= 8 {
		n += bits.OnesCount64(binary.LittleEndian.Uint64(a) ^ binary.LittleEndian.Uint64(b))
		a, b = a[8:], b[8:]
	}
	for i := range b {
		n += bits.OnesCount8(a[i] ^ b[i])
	}

	for len(long) >= 32 {
		x := long[:32:32]
		n += bits.OnesCount64(binary.LittleEndian.Uint64(x)) +
			bits.OnesCount64(binary.LittleEndian.Uint64(x[8:])) +
			bits.OnesCount64(binary.LittleEndian.Uint64(x[16:])) +
			bits.OnesCount64(binary.LittleEndian.Uint64(x[24:]))
		long = long[32:]
	}
	for len(long) >= 8 {
		n += bits.OnesCount64(binary.LittleEndian.Uint64(long))
		long = long[8:]
	}
	for _, v := range long {
		n += bits.OnesCount8(v)
	}
	return uint64(n)
}
