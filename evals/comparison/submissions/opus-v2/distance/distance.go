// Package fingerprints compares binary fingerprints.
package fingerprints

import (
	"encoding/binary"
	"math/bits"
)

// Distance counts differing bits. Missing bytes are zero.
// Inputs may overlap. Neither input may be modified.
func Distance(a, b []byte) uint64 {
	if len(a) < 8 && len(b) < 8 {
		return uint64(bits.OnesCount64(loadShort(a) ^ loadShort(b)))
	}
	if len(a) < len(b) {
		a, b = b, a
	}
	// a is the longer input. Its first m bytes are compared with b; the
	// remaining bytes up to end are compared with zeros.
	m, end := len(b), len(a)
	le := binary.LittleEndian
	var n uint64
	if m >= 8 {
		i := 0
		if useCSA && m >= blockSize {
			i = m &^ (blockSize - 1)
			n = xorBlocks(a[:i], b[:i])
		}
		for ; i+32 <= m; i += 32 {
			x, y := a[i:i+32], b[i:i+32]
			n += uint64(bits.OnesCount64(le.Uint64(x)^le.Uint64(y)) +
				bits.OnesCount64(le.Uint64(x[8:])^le.Uint64(y[8:])) +
				bits.OnesCount64(le.Uint64(x[16:])^le.Uint64(y[16:])) +
				bits.OnesCount64(le.Uint64(x[24:])^le.Uint64(y[24:])))
		}
		for ; i+8 <= m; i += 8 {
			n += uint64(bits.OnesCount64(le.Uint64(a[i:]) ^ le.Uint64(b[i:])))
		}
		if r := m - i; r > 0 {
			// Reload the final 8 bytes and keep only the r uncounted ones,
			// which are the high bytes of a little-endian word.
			x := le.Uint64(a[m-8:]) ^ le.Uint64(b[m-8:])
			n += uint64(bits.OnesCount64(x >> (64 - 8*r)))
		}
	} else if m > 0 {
		n = uint64(bits.OnesCount64(loadShort(a[:m]) ^ loadShort(b)))
	}

	i := m
	if useCSA && end-i >= blockSize {
		j := i + (end-i)&^(blockSize-1)
		n += onesBlocks(a[i:j])
		i = j
	}
	if end >= 8 {
		for ; i+32 <= end; i += 32 {
			x := a[i : i+32]
			n += uint64(bits.OnesCount64(le.Uint64(x)) + bits.OnesCount64(le.Uint64(x[8:])) +
				bits.OnesCount64(le.Uint64(x[16:])) + bits.OnesCount64(le.Uint64(x[24:])))
		}
		for ; i+8 <= end; i += 8 {
			n += uint64(bits.OnesCount64(le.Uint64(a[i:])))
		}
		if r := end - i; r > 0 {
			n += uint64(bits.OnesCount64(le.Uint64(a[end-8:]) >> (64 - 8*r)))
		}
	} else if end > i {
		n += uint64(bits.OnesCount64(loadShort(a[i:])))
	}
	return n
}

// blockSize is the number of bytes consumed per carry-save adder round.
// Inputs of at least this size use the carry-save kernels when useCSA is set.
const blockSize = 128

// loadShort loads fewer than 8 bytes as a little-endian word: byte k lands
// in bits 8k to 8k+7 whatever len(p) is, so loads of different lengths line
// up for XOR, with missing bytes reading as zero.
func loadShort(p []byte) uint64 {
	var x uint64
	n := len(p)
	if n&4 != 0 {
		x = uint64(binary.LittleEndian.Uint32(p))
	}
	if n&2 != 0 {
		x |= uint64(binary.LittleEndian.Uint16(p[n&4:])) << (8 * (n & 4))
	}
	if n&1 != 0 {
		x |= uint64(p[n-1]) << (8 * (n - 1))
	}
	return x
}

// csa is a carry-save adder: it adds three bit vectors bitwise into a carry
// vector h and a sum vector l.
func csa(a, b, c uint64) (h, l uint64) {
	u := a ^ b
	return a&b | u&c, u ^ c
}

// xorBlocks counts the set bits of a XOR b with a Harley-Seal carry-save
// adder tree, so only one word in sixteen needs a popcount.
// len(a) == len(b), and both are multiples of blockSize.
func xorBlocks(a, b []byte) uint64 {
	le := binary.LittleEndian
	var total, ones, twos, fours, eights uint64
	b = b[:len(a)]
	for i := 0; i+blockSize <= len(a); i += blockSize {
		x, y := a[i:i+blockSize], b[i:i+blockSize]
		var twosA, twosB, foursA, foursB, eightsA, eightsB, sixteens uint64
		twosA, ones = csa(ones, le.Uint64(x[0:])^le.Uint64(y[0:]), le.Uint64(x[8:])^le.Uint64(y[8:]))
		twosB, ones = csa(ones, le.Uint64(x[16:])^le.Uint64(y[16:]), le.Uint64(x[24:])^le.Uint64(y[24:]))
		foursA, twos = csa(twos, twosA, twosB)
		twosA, ones = csa(ones, le.Uint64(x[32:])^le.Uint64(y[32:]), le.Uint64(x[40:])^le.Uint64(y[40:]))
		twosB, ones = csa(ones, le.Uint64(x[48:])^le.Uint64(y[48:]), le.Uint64(x[56:])^le.Uint64(y[56:]))
		foursB, twos = csa(twos, twosA, twosB)
		eightsA, fours = csa(fours, foursA, foursB)
		twosA, ones = csa(ones, le.Uint64(x[64:])^le.Uint64(y[64:]), le.Uint64(x[72:])^le.Uint64(y[72:]))
		twosB, ones = csa(ones, le.Uint64(x[80:])^le.Uint64(y[80:]), le.Uint64(x[88:])^le.Uint64(y[88:]))
		foursA, twos = csa(twos, twosA, twosB)
		twosA, ones = csa(ones, le.Uint64(x[96:])^le.Uint64(y[96:]), le.Uint64(x[104:])^le.Uint64(y[104:]))
		twosB, ones = csa(ones, le.Uint64(x[112:])^le.Uint64(y[112:]), le.Uint64(x[120:])^le.Uint64(y[120:]))
		foursB, twos = csa(twos, twosA, twosB)
		eightsB, fours = csa(fours, foursA, foursB)
		sixteens, eights = csa(eights, eightsA, eightsB)
		total += uint64(bits.OnesCount64(sixteens))
	}
	return 16*total + 8*uint64(bits.OnesCount64(eights)) + 4*uint64(bits.OnesCount64(fours)) +
		2*uint64(bits.OnesCount64(twos)) + uint64(bits.OnesCount64(ones))
}

// onesBlocks is xorBlocks for a single input. len(a) is a multiple of
// blockSize.
func onesBlocks(a []byte) uint64 {
	le := binary.LittleEndian
	var total, ones, twos, fours, eights uint64
	for i := 0; i+blockSize <= len(a); i += blockSize {
		x := a[i : i+blockSize]
		var twosA, twosB, foursA, foursB, eightsA, eightsB, sixteens uint64
		twosA, ones = csa(ones, le.Uint64(x[0:]), le.Uint64(x[8:]))
		twosB, ones = csa(ones, le.Uint64(x[16:]), le.Uint64(x[24:]))
		foursA, twos = csa(twos, twosA, twosB)
		twosA, ones = csa(ones, le.Uint64(x[32:]), le.Uint64(x[40:]))
		twosB, ones = csa(ones, le.Uint64(x[48:]), le.Uint64(x[56:]))
		foursB, twos = csa(twos, twosA, twosB)
		eightsA, fours = csa(fours, foursA, foursB)
		twosA, ones = csa(ones, le.Uint64(x[64:]), le.Uint64(x[72:]))
		twosB, ones = csa(ones, le.Uint64(x[80:]), le.Uint64(x[88:]))
		foursA, twos = csa(twos, twosA, twosB)
		twosA, ones = csa(ones, le.Uint64(x[96:]), le.Uint64(x[104:]))
		twosB, ones = csa(ones, le.Uint64(x[112:]), le.Uint64(x[120:]))
		foursB, twos = csa(twos, twosA, twosB)
		eightsB, fours = csa(fours, foursA, foursB)
		sixteens, eights = csa(eights, eightsA, eightsB)
		total += uint64(bits.OnesCount64(sixteens))
	}
	return 16*total + 8*uint64(bits.OnesCount64(eights)) + 4*uint64(bits.OnesCount64(fours)) +
		2*uint64(bits.OnesCount64(twos)) + uint64(bits.OnesCount64(ones))
}
