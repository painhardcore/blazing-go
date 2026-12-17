// Package fingerprints compares binary fingerprints.
package fingerprints

import (
	"encoding/binary"
	"math/bits"
)

// Distance counts differing bits. Missing bytes are zero.
// Inputs may overlap. Neither input may be modified.
func Distance(a, b []byte) uint64 {
	if len(a) == len(b) && len(a) >= 8 && len(a) <= 16 {
		// The first and last words cover the input. Shift away the bytes
		// counted twice, including the whole last word for length 8.
		last := len(a) - 8
		lo := word(a) ^ word(b)
		hi := word(a[last:]) ^ word(b[last:])
		return uint64(bits.OnesCount64(lo) + bits.OnesCount64(hi>>(8*(16-len(a)))))
	}
	if len(a) < len(b) {
		a, b = b, a
	}
	// Count the common prefix in 64-byte blocks. Fixed bounds let the
	// compiler check each block once instead of checking every load.
	var n uint64
	i := 0

	for ; i <= len(b)-64; i += 64 {
		ax := a[i : i+64 : i+64]
		bx := b[i : i+64 : i+64]
		n += uint64(bits.OnesCount64(word(ax)^word(bx)) +
			bits.OnesCount64(word(ax[8:])^word(bx[8:])) +
			bits.OnesCount64(word(ax[16:])^word(bx[16:])) +
			bits.OnesCount64(word(ax[24:])^word(bx[24:])) +
			bits.OnesCount64(word(ax[32:])^word(bx[32:])) +
			bits.OnesCount64(word(ax[40:])^word(bx[40:])) +
			bits.OnesCount64(word(ax[48:])^word(bx[48:])) +
			bits.OnesCount64(word(ax[56:])^word(bx[56:])))
	}
	for ; i <= len(b)-8; i += 8 {
		ax := a[i : i+8]
		bx := b[i : i+8]
		n += uint64(bits.OnesCount64(word(ax) ^ word(bx)))
	}
	for ; i < len(b); i++ {
		n += uint64(bits.OnesCount8(a[i] ^ b[i]))
	}
	if len(a) > len(b) {
		return n + weight(a[len(b):])
	}
	return n
}

// weight counts set bits in the unmatched suffix.
func weight(a []byte) uint64 {
	var n uint64
	i := 0
	for ; i <= len(a)-64; i += 64 {
		ax := a[i : i+64 : i+64]
		n += uint64(bits.OnesCount64(word(ax)))
		n += uint64(bits.OnesCount64(word(ax[8:])))
		n += uint64(bits.OnesCount64(word(ax[16:])))
		n += uint64(bits.OnesCount64(word(ax[24:])))
		n += uint64(bits.OnesCount64(word(ax[32:])))
		n += uint64(bits.OnesCount64(word(ax[40:])))
		n += uint64(bits.OnesCount64(word(ax[48:])))
		n += uint64(bits.OnesCount64(word(ax[56:])))
	}
	for ; i <= len(a)-8; i += 8 {
		ax := a[i : i+8]
		n += uint64(bits.OnesCount64(word(ax)))
	}
	for ; i < len(a); i++ {
		n += uint64(bits.OnesCount8(a[i]))
	}
	return n
}

func word(p []byte) uint64 { return binary.LittleEndian.Uint64(p) }
