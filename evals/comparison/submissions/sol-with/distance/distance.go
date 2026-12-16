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
		x, y := a[:32], b[:32]
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x)^binary.LittleEndian.Uint64(y))) +
			uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[8:])^binary.LittleEndian.Uint64(y[8:]))) +
			uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[16:])^binary.LittleEndian.Uint64(y[16:]))) +
			uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[24:])^binary.LittleEndian.Uint64(y[24:])))
		a, b = a[32:], b[32:]
	}
	for len(b) >= 8 {
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(a) ^ binary.LittleEndian.Uint64(b)))
		a, b = a[8:], b[8:]
	}
	for i, v := range b {
		n += uint64(bits.OnesCount8(a[i] ^ v))
	}
	a = a[len(b):]
	for len(a) >= 32 {
		x := a[:32]
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x))) +
			uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[8:]))) +
			uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[16:]))) +
			uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[24:])))
		a = a[32:]
	}
	for len(a) >= 8 {
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(a)))
		a = a[8:]
	}
	for _, v := range a {
		n += uint64(bits.OnesCount8(v))
	}
	return n
}
