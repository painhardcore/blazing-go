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

	var total uint64
	if len(a) != len(b) {
		total = countBits(a[len(b):])
		a = a[:len(b)]
	}
	if len(b) <= 16 {
		return total + shortDistance(a, b)
	}
	return total + wordDistance(a, b)
}

func xorWord(a, b []byte) uint64 {
	return uint64(bits.OnesCount64(binary.LittleEndian.Uint64(a) ^ binary.LittleEndian.Uint64(b)))
}

// wordDistance processes slices of equal length.
func wordDistance(a, b []byte) uint64 {
	const block = 128
	var total uint64

	// Match the capacities and guard both lengths so the compiler can
	// advance both slices without checking for a zero-capacity result.
	a, b = a[:len(b):len(b)], b[:len(b):len(b)]
	for len(b) > block && len(a) > block {
		x, y := a[:block], b[:block]
		total += xorWord(x, y)
		total += xorWord(x[8:], y[8:])
		total += xorWord(x[16:], y[16:])
		total += xorWord(x[24:], y[24:])
		total += xorWord(x[32:], y[32:])
		total += xorWord(x[40:], y[40:])
		total += xorWord(x[48:], y[48:])
		total += xorWord(x[56:], y[56:])
		total += xorWord(x[64:], y[64:])
		total += xorWord(x[72:], y[72:])
		total += xorWord(x[80:], y[80:])
		total += xorWord(x[88:], y[88:])
		total += xorWord(x[96:], y[96:])
		total += xorWord(x[104:], y[104:])
		total += xorWord(x[112:], y[112:])
		total += xorWord(x[120:], y[120:])
		a, b = a[block:], b[block:]
	}
	for len(b) > 16 {
		total += xorWord(a, b)
		a, b = a[8:], b[8:]
	}
	return total + shortDistance(a, b)
}

// shortDistance processes up to 16 bytes from each slice.
func shortDistance(a, b []byte) uint64 {
	n := len(b)
	switch {
	case n >= 8:
		// The last load can overlap the first. Shift out the bytes already counted.
		first := binary.LittleEndian.Uint64(a) ^ binary.LittleEndian.Uint64(b)
		last := binary.LittleEndian.Uint64(a[n-8:]) ^ binary.LittleEndian.Uint64(b[n-8:])
		return uint64(bits.OnesCount64(first) + bits.OnesCount64(last>>uint((16-n)*8)))
	case n >= 4:
		// Align the two loads in one word. Overlapping bits occupy the same positions.
		first := binary.LittleEndian.Uint32(a) ^ binary.LittleEndian.Uint32(b)
		last := binary.LittleEndian.Uint32(a[n-4:]) ^ binary.LittleEndian.Uint32(b[n-4:])
		return uint64(bits.OnesCount64(uint64(first) | uint64(last)<<uint((n-4)*8)))
	}
	var total uint64
	for i, v := range b {
		total += uint64(bits.OnesCount8(a[i] ^ v))
	}
	return total
}

// countBits handles the unmatched suffix as if it were compared with zeros.
func countBits(a []byte) uint64 {
	const block = 128
	var total uint64
	a = a[:len(a):len(a)]
	for len(a) >= block {
		x := a[:block]
		total += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x)))
		total += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[8:])))
		total += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[16:])))
		total += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[24:])))
		total += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[32:])))
		total += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[40:])))
		total += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[48:])))
		total += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[56:])))
		total += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[64:])))
		total += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[72:])))
		total += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[80:])))
		total += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[88:])))
		total += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[96:])))
		total += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[104:])))
		total += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[112:])))
		total += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(x[120:])))
		a = a[block:]
	}
	for len(a) >= 8 {
		total += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(a)))
		a = a[8:]
	}
	for _, v := range a {
		total += uint64(bits.OnesCount8(v))
	}
	return total
}
