// Package fingerprints compares binary fingerprints.
package fingerprints

import (
	"encoding/binary"
	"math/bits"
)

// csaMin is the shortest run of bytes that goes through the carry-save
// kernel. Shorter runs use the word kernel, which has less setup.
const csaMin = 512

// Distance counts differing bits. Missing bytes are zero.
// Inputs may overlap. Neither input may be modified.
func Distance(a, b []byte) uint64 {
	if len(a) < len(b) {
		a, b = b, a
	}
	if len(a) == len(b) && len(a) < csaMin {
		// Equal lengths, the common fingerprint case: no tail to count.
		return xorWords(a, b)
	}
	// a is at least as long as b. Bytes of a past len(b) differ from the
	// implicit zero bytes of b, so they contribute their own bit counts.
	if len(a) < csaMin {
		return xorWords(a[:len(b)], b) + onesWords(a[len(b):])
	}
	return xorCount(a[:len(b)], b) + onesCount(a[len(b):])
}

// xorCount counts the set bits of a[i]^b[i] over len(b) bytes. len(a) >= len(b).
func xorCount(a, b []byte) uint64 {
	if len(b) < csaMin {
		return xorWords(a, b)
	}
	n := len(b) &^ 127
	return xorCSA(a[:n], b[:n]) + xorWords(a[n:len(b)], b[n:])
}

// onesCount counts the set bits of a.
func onesCount(a []byte) uint64 {
	if len(a) < csaMin {
		return onesWords(a)
	}
	n := len(a) &^ 127
	return onesCSA(a[:n]) + onesWords(a[n:])
}

// csa is a bitwise full adder. It returns the carries and the sums of a, b, c.
func csa(a, b, c uint64) (carry, sum uint64) {
	u := a ^ b
	return (a & b) | (u & c), u ^ c
}

// xorCSA counts the bits of a[i]^b[i] for len(b) a multiple of 128.
// Each block of 16 words is reduced by a carry-save adder tree, so one
// popcount covers 16 words instead of one per word.
func xorCSA(a, b []byte) uint64 {
	var total, ones, twos, fours, eights uint64
	for i := 0; i < len(b); i += 128 {
		aa := a[i : i+128 : i+128]
		bb := b[i : i+128 : i+128]
		var t0, t1, f0, f1, e0, e1, sixteens uint64
		t0, ones = csa(ones, w(aa, 0)^w(bb, 0), w(aa, 8)^w(bb, 8))
		t1, ones = csa(ones, w(aa, 16)^w(bb, 16), w(aa, 24)^w(bb, 24))
		f0, twos = csa(twos, t0, t1)
		t0, ones = csa(ones, w(aa, 32)^w(bb, 32), w(aa, 40)^w(bb, 40))
		t1, ones = csa(ones, w(aa, 48)^w(bb, 48), w(aa, 56)^w(bb, 56))
		f1, twos = csa(twos, t0, t1)
		e0, fours = csa(fours, f0, f1)
		t0, ones = csa(ones, w(aa, 64)^w(bb, 64), w(aa, 72)^w(bb, 72))
		t1, ones = csa(ones, w(aa, 80)^w(bb, 80), w(aa, 88)^w(bb, 88))
		f0, twos = csa(twos, t0, t1)
		t0, ones = csa(ones, w(aa, 96)^w(bb, 96), w(aa, 104)^w(bb, 104))
		t1, ones = csa(ones, w(aa, 112)^w(bb, 112), w(aa, 120)^w(bb, 120))
		f1, twos = csa(twos, t0, t1)
		e1, fours = csa(fours, f0, f1)
		sixteens, eights = csa(eights, e0, e1)
		total += 16 * uint64(bits.OnesCount64(sixteens))
	}
	return total + 8*uint64(bits.OnesCount64(eights)) + 4*uint64(bits.OnesCount64(fours)) +
		2*uint64(bits.OnesCount64(twos)) + uint64(bits.OnesCount64(ones))
}

// onesCSA counts the set bits of a for len(a) a multiple of 128.
func onesCSA(a []byte) uint64 {
	var total, ones, twos, fours, eights uint64
	for i := 0; i < len(a); i += 128 {
		aa := a[i : i+128 : i+128]
		var t0, t1, f0, f1, e0, e1, sixteens uint64
		t0, ones = csa(ones, w(aa, 0), w(aa, 8))
		t1, ones = csa(ones, w(aa, 16), w(aa, 24))
		f0, twos = csa(twos, t0, t1)
		t0, ones = csa(ones, w(aa, 32), w(aa, 40))
		t1, ones = csa(ones, w(aa, 48), w(aa, 56))
		f1, twos = csa(twos, t0, t1)
		e0, fours = csa(fours, f0, f1)
		t0, ones = csa(ones, w(aa, 64), w(aa, 72))
		t1, ones = csa(ones, w(aa, 80), w(aa, 88))
		f0, twos = csa(twos, t0, t1)
		t0, ones = csa(ones, w(aa, 96), w(aa, 104))
		t1, ones = csa(ones, w(aa, 112), w(aa, 120))
		f1, twos = csa(twos, t0, t1)
		e1, fours = csa(fours, f0, f1)
		sixteens, eights = csa(eights, e0, e1)
		total += 16 * uint64(bits.OnesCount64(sixteens))
	}
	return total + 8*uint64(bits.OnesCount64(eights)) + 4*uint64(bits.OnesCount64(fours)) +
		2*uint64(bits.OnesCount64(twos)) + uint64(bits.OnesCount64(ones))
}

// xorWords counts the set bits of a[i]^b[i] over len(b) bytes with plain
// word popcounts: 64-byte blocks with two accumulators, then 8-byte words,
// then single bytes.
func xorWords(a, b []byte) uint64 {
	var s0, s1 uint64
	i, n := 0, len(b)
	for ; i+64 <= n; i += 64 {
		x := a[i : i+64 : i+64]
		y := b[i : i+64 : i+64]
		s0 += uint64(bits.OnesCount64(w(x, 0)^w(y, 0))) + uint64(bits.OnesCount64(w(x, 16)^w(y, 16))) +
			uint64(bits.OnesCount64(w(x, 32)^w(y, 32))) + uint64(bits.OnesCount64(w(x, 48)^w(y, 48)))
		s1 += uint64(bits.OnesCount64(w(x, 8)^w(y, 8))) + uint64(bits.OnesCount64(w(x, 24)^w(y, 24))) +
			uint64(bits.OnesCount64(w(x, 40)^w(y, 40))) + uint64(bits.OnesCount64(w(x, 56)^w(y, 56)))
	}
	for ; i+8 <= n; i += 8 {
		s0 += uint64(bits.OnesCount64(w(a[i:], 0) ^ w(b[i:], 0)))
	}
	for ; i < n; i++ {
		s1 += uint64(bits.OnesCount8(a[i] ^ b[i]))
	}
	return s0 + s1
}

// onesWords counts the set bits of a with the same shape as xorWords.
func onesWords(a []byte) uint64 {
	var s0, s1 uint64
	i, n := 0, len(a)
	for ; i+64 <= n; i += 64 {
		x := a[i : i+64 : i+64]
		s0 += uint64(bits.OnesCount64(w(x, 0))) + uint64(bits.OnesCount64(w(x, 16))) +
			uint64(bits.OnesCount64(w(x, 32))) + uint64(bits.OnesCount64(w(x, 48)))
		s1 += uint64(bits.OnesCount64(w(x, 8))) + uint64(bits.OnesCount64(w(x, 24))) +
			uint64(bits.OnesCount64(w(x, 40))) + uint64(bits.OnesCount64(w(x, 56)))
	}
	for ; i+8 <= n; i += 8 {
		s0 += uint64(bits.OnesCount64(w(a[i:], 0)))
	}
	for ; i < n; i++ {
		s1 += uint64(bits.OnesCount8(a[i]))
	}
	return s0 + s1
}

// w loads the little-endian 8-byte word at a[k:].
func w(a []byte, k int) uint64 {
	return binary.LittleEndian.Uint64(a[k:])
}
