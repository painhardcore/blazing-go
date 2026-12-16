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
	tail := a[len(b):]
	a = a[:len(b)]
	var n uint64
	// Process a cache line per iteration to amortize loop overhead.
	for len(b) >= 64 {
		_ = a[63] // Check all of a's word loads at once.
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(a) ^ binary.LittleEndian.Uint64(b)))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(a[8:]) ^ binary.LittleEndian.Uint64(b[8:])))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(a[16:]) ^ binary.LittleEndian.Uint64(b[16:])))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(a[24:]) ^ binary.LittleEndian.Uint64(b[24:])))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(a[32:]) ^ binary.LittleEndian.Uint64(b[32:])))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(a[40:]) ^ binary.LittleEndian.Uint64(b[40:])))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(a[48:]) ^ binary.LittleEndian.Uint64(b[48:])))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(a[56:]) ^ binary.LittleEndian.Uint64(b[56:])))
		a, b = a[64:], b[64:]
	}
	for len(b) >= 8 {
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(a) ^ binary.LittleEndian.Uint64(b)))
		a, b = a[8:], b[8:]
	}
	if len(b) >= 4 {
		n += uint64(bits.OnesCount32(binary.LittleEndian.Uint32(a) ^ binary.LittleEndian.Uint32(b)))
		a, b = a[4:], b[4:]
	}
	for i, v := range b {
		n += uint64(bits.OnesCount8(a[i] ^ v))
	}
	for len(tail) >= 64 {
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(tail)))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(tail[8:])))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(tail[16:])))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(tail[24:])))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(tail[32:])))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(tail[40:])))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(tail[48:])))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(tail[56:])))
		tail = tail[64:]
	}
	for len(tail) >= 8 {
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(tail)))
		tail = tail[8:]
	}
	for _, v := range tail {
		n += uint64(bits.OnesCount8(v))
	}
	return n
}
