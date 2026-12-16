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

	// Process the common prefix in 64-byte blocks to amortize loop and bounds checks.
	var n uint64
	if len(b) >= 64 {
		offset := 0
		for ; offset <= len(b)-64; offset += 64 {
			aa := (*[64]byte)(a[offset:])
			bb := (*[64]byte)(b[offset:])
			n += wordDistance(aa[0:], bb[0:])
			n += wordDistance(aa[8:], bb[8:])
			n += wordDistance(aa[16:], bb[16:])
			n += wordDistance(aa[24:], bb[24:])
			n += wordDistance(aa[32:], bb[32:])
			n += wordDistance(aa[40:], bb[40:])
			n += wordDistance(aa[48:], bb[48:])
			n += wordDistance(aa[56:], bb[56:])
		}
		a = a[offset:]
		b = b[offset:]
	}

	if len(b) >= 8 {
		i := 0
		for ; i <= len(b)-8; i += 8 {
			n += wordDistance(a[i:], b[i:])
		}
		if i < len(b) {
			// Read the last full word and discard bytes already counted.
			j := len(b) - 8
			x := binary.LittleEndian.Uint64(a[j:]) ^ binary.LittleEndian.Uint64(b[j:])
			n += uint64(bits.OnesCount64(x >> uint(8*(i-j))))
		}
	} else {
		for i, x := range b {
			n += uint64(bits.OnesCount8(a[i] ^ x))
		}
	}

	if len(a) == len(b) {
		return n
	}
	return n + countBits(a[len(b):])
}

// The unmatched suffix is compared with zeros.
func countBits(a []byte) uint64 {
	var n uint64
	i := 0
	for ; i <= len(a)-64; i += 64 {
		p := (*[64]byte)(a[i:])
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(p[0:])))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(p[8:])))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(p[16:])))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(p[24:])))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(p[32:])))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(p[40:])))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(p[48:])))
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(p[56:])))
	}
	a = a[i:]
	for len(a) >= 8 {
		n += uint64(bits.OnesCount64(binary.LittleEndian.Uint64(a)))
		a = a[8:]
	}
	for _, x := range a {
		n += uint64(bits.OnesCount8(x))
	}
	return n
}

func wordDistance(a, b []byte) uint64 {
	return uint64(bits.OnesCount64(binary.LittleEndian.Uint64(a) ^ binary.LittleEndian.Uint64(b)))
}
