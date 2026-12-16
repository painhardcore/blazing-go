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

	if len(a) == len(b) && len(b) >= 8 && len(b) < 16 {
		first := binary.LittleEndian.Uint64(a) ^ binary.LittleEndian.Uint64(b)
		last := binary.LittleEndian.Uint64(a[len(a)-8:]) ^ binary.LittleEndian.Uint64(b[len(b)-8:])
		// In the last word, discard the low bytes already counted in first.
		shift := 8 * uint(16-len(b))
		return uint64(bits.OnesCount64(first) + bits.OnesCount64(last>>shift))
	}
	var n uint64
	// Unroll the common prefix eight words at a time to amortize loop overhead.
	for len(a) >= 64 && len(b) >= 64 {
		x, y := a[:64:64], b[:64:64]
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x) ^ binary.LittleEndian.Uint64(y)))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[8:]) ^ binary.LittleEndian.Uint64(y[8:])))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[16:]) ^ binary.LittleEndian.Uint64(y[16:])))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[24:]) ^ binary.LittleEndian.Uint64(y[24:])))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[32:]) ^ binary.LittleEndian.Uint64(y[32:])))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[40:]) ^ binary.LittleEndian.Uint64(y[40:])))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[48:]) ^ binary.LittleEndian.Uint64(y[48:])))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[56:]) ^ binary.LittleEndian.Uint64(y[56:])))
		a = a[64:]
		b = b[64:]
	}
	for len(a) >= 8 && len(b) >= 8 {
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(a) ^ binary.LittleEndian.Uint64(b)))
		a = a[8:]
		b = b[8:]
	}
	for i, v := range b {
		n += uint64(bits.OnesCount8(a[i] ^ v))
	}
	// Past the end of b, a differs from implicit zero bytes.
	a = a[len(b):]
	for len(a) >= 64 {
		x := a[:64:64]
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x)))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[8:])))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[16:])))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[24:])))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[32:])))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[40:])))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[48:])))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[56:])))
		a = a[64:]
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
