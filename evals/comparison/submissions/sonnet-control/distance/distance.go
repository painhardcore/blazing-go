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
	// Now len(a) >= len(b); bytes of a beyond len(b) are compared with zero.
	// Nothing is allocated and the inputs are only read.
	var n0, n1, n2, n3 int
	i := 0
	for ; i+32 <= len(b); i += 32 {
		x := (*[32]byte)(a[i:])
		y := (*[32]byte)(b[i:])
		n0 += bits.OnesCount64(binary.LittleEndian.Uint64(x[0:]) ^ binary.LittleEndian.Uint64(y[0:]))
		n1 += bits.OnesCount64(binary.LittleEndian.Uint64(x[8:]) ^ binary.LittleEndian.Uint64(y[8:]))
		n2 += bits.OnesCount64(binary.LittleEndian.Uint64(x[16:]) ^ binary.LittleEndian.Uint64(y[16:]))
		n3 += bits.OnesCount64(binary.LittleEndian.Uint64(x[24:]) ^ binary.LittleEndian.Uint64(y[24:]))
	}
	for ; i+8 <= len(b); i += 8 {
		n0 += bits.OnesCount64(binary.LittleEndian.Uint64(a[i:]) ^ binary.LittleEndian.Uint64(b[i:]))
	}
	for ; i < len(b); i++ {
		n1 += bits.OnesCount8(a[i] ^ b[i])
	}
	// Tail of the longer input: popcount only.
	t := a[len(b):]
	for len(t) >= 32 {
		x := (*[32]byte)(t)
		n0 += bits.OnesCount64(binary.LittleEndian.Uint64(x[0:]))
		n1 += bits.OnesCount64(binary.LittleEndian.Uint64(x[8:]))
		n2 += bits.OnesCount64(binary.LittleEndian.Uint64(x[16:]))
		n3 += bits.OnesCount64(binary.LittleEndian.Uint64(x[24:]))
		t = t[32:]
	}
	for len(t) >= 8 {
		n0 += bits.OnesCount64(binary.LittleEndian.Uint64(t))
		t = t[8:]
	}
	for _, v := range t {
		n1 += bits.OnesCount8(v)
	}
	return uint64(n0 + n1 + n2 + n3)
}
