// Package fingerprints compares binary fingerprints.
package fingerprints

import (
	"encoding/binary"
	"math/bits"
)

// Distance counts differing bits. Missing bytes are zero.
// Inputs may overlap. Neither input may be modified.
//
// The result is the sum of popcount(a[i] ^ b[i]) over i < max(len(a), len(b)),
// with out-of-range bytes treated as zero. The common prefix is XORed and
// counted word-at-a-time; the tail of the longer input is counted alone.
// No allocation is made.
func Distance(a, b []byte) uint64 {
	if len(a) > len(b) {
		a, b = b, a
	}
	// len(a) <= len(b) from here on.
	return xorOnes(a, b[:len(a)]) + ones(b[len(a):])
}

// xorOnes returns the number of set bits in a[i] ^ b[i] for all i < len(a).
// It requires len(b) >= len(a).
//
// The main loop handles 64 bytes per iteration into eight independent
// accumulators, which keeps the popcount units busy on a single core.
func xorOnes(a, b []byte) uint64 {
	b = b[:len(a)]
	var n0, n1, n2, n3, n4, n5, n6, n7 uint64
	for len(a) >= 64 && len(b) >= 64 {
		x := a[:64]
		y := b[:64]
		n0 += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[0:]) ^ binary.LittleEndian.Uint64(y[0:])))
		n1 += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[8:]) ^ binary.LittleEndian.Uint64(y[8:])))
		n2 += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[16:]) ^ binary.LittleEndian.Uint64(y[16:])))
		n3 += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[24:]) ^ binary.LittleEndian.Uint64(y[24:])))
		n4 += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[32:]) ^ binary.LittleEndian.Uint64(y[32:])))
		n5 += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[40:]) ^ binary.LittleEndian.Uint64(y[40:])))
		n6 += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[48:]) ^ binary.LittleEndian.Uint64(y[48:])))
		n7 += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[56:]) ^ binary.LittleEndian.Uint64(y[56:])))
		a = a[64:]
		b = b[64:]
	}
	n := n0 + n1 + n2 + n3 + n4 + n5 + n6 + n7
	for len(a) >= 8 && len(b) >= 8 {
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(a) ^ binary.LittleEndian.Uint64(b)))
		a = a[8:]
		b = b[8:]
	}
	for i := range a {
		n += uint64(bits.OnesCount8(a[i] ^ b[i]))
	}
	return n
}

// ones returns the number of set bits in p.
func ones(p []byte) uint64 {
	var n0, n1, n2, n3, n4, n5, n6, n7 uint64
	for len(p) >= 64 {
		x := p[:64]
		n0 += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[0:])))
		n1 += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[8:])))
		n2 += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[16:])))
		n3 += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[24:])))
		n4 += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[32:])))
		n5 += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[40:])))
		n6 += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[48:])))
		n7 += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[56:])))
		p = p[64:]
	}
	n := n0 + n1 + n2 + n3 + n4 + n5 + n6 + n7
	for len(p) >= 8 {
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(p)))
		p = p[8:]
	}
	for _, v := range p {
		n += uint64(bits.OnesCount8(v))
	}
	return n
}
