// Package fingerprints compares binary fingerprints.
package fingerprints

import (
	"encoding/binary"
	"math/bits"
)

// Distance counts differing bits. Missing bytes are zero.
// Inputs may overlap. Neither input may be modified.
func Distance(a, b []byte) uint64 {
	// Make a the longer input. Bits past the end of b are compared
	// against zero, so they simply count as set bits of a.
	if len(a) < len(b) {
		a, b = b, a
	}
	la, lb := len(a), len(b)

	// Common prefix a[:lb] ^ b: 64-byte blocks, then whole words, then
	// the final 1..7 bytes as one overlapping load of the last word with
	// the already-counted low bytes shifted out.
	var n uint64
	i := 0
	if lb >= 64 {
		n = xorBlocks(a[:lb], b)
		i = lb &^ 63
	}
	if lb >= 8 {
		c := 0
		for ; i+8 <= lb; i += 8 {
			c += bits.OnesCount64(load(a[i:]) ^ load(b[i:]))
		}
		if r := lb - i; r > 0 {
			c += bits.OnesCount64((load(a[lb-8:]) ^ load(b[lb-8:])) >> (64 - 8*uint(r)))
		}
		n += uint64(c)
	} else if lb > 0 {
		n += uint64(bits.OnesCount64(partial(a[:lb]) ^ partial(b)))
	}
	if la == lb {
		return n
	}

	// Suffix of the longer input, compared against implicit zeros.
	i = lb
	if la-lb >= 64 {
		n += onesBlocks(a[lb:])
		i += (la - lb) &^ 63
	}
	if la >= 8 {
		c := 0
		for ; i+8 <= la; i += 8 {
			c += bits.OnesCount64(load(a[i:]))
		}
		if r := la - i; r > 0 {
			// Bytes before i are valid memory of a and already counted.
			c += bits.OnesCount64(load(a[la-8:]) >> (64 - 8*uint(r)))
		}
		n += uint64(c)
	} else {
		n += uint64(bits.OnesCount64(partial(a[lb:])))
	}
	return n
}

// Implementation notes.
//
// Words are read with binary.LittleEndian, which compiles to a single
// unaligned load on amd64/arm64 and is correct on every platform; any
// fixed byte order works because only bit counts matter.
//
// Bulk data is counted with a Harley-Seal carry-save adder network: each
// 64-byte block is folded into running "ones", "twos" and "fours"
// bit-sliced counters and only the "eights" carry is popcounted, i.e. one
// popcount per 8 words instead of 8. This matters on portable builds
// (GOAMD64=v1, the default), where every bits.OnesCount64 is a runtime
// CPU-feature branch plus a fallback call; a loop of per-word popcounts
// is limited by those branches and by register spills around the call.
//
// Block loops use a single index over equal-length slices and convert each
// block to *[64]byte, so bounds checks happen once per block rather than
// once per load. (Measured alternatives that lost on this design point:
// per-word bits.OnesCount64 with 4-8 accumulators, a 128-byte Harley-Seal
// block, and a CSA tree with shorter dependency chains; all were equal or
// slower because the loops are instruction-throughput bound.)

// csa is a carry-save adder: it returns the carry (h) and sum (l) bits of
// a+b+c computed independently in each bit position.
func csa(a, b, c uint64) (h, l uint64) {
	u := a ^ b
	return a&b | u&c, u ^ c
}

func load(p []byte) uint64 { return binary.LittleEndian.Uint64(p) }

// xorBlocks counts the set bits of a^b over the first len(a)&^63 bytes.
// It requires len(b) >= len(a).
func xorBlocks(a, b []byte) uint64 {
	n := len(a) &^ 63
	a, b = a[:n], b[:n]
	var ones, twos, fours, twosA, twosB, foursA, foursB, eights uint64
	var total uint64
	for i := 0; i < n; i += 64 {
		x := (*[64]byte)(a[i : i+64])
		y := (*[64]byte)(b[i : i+64])
		twosA, ones = csa(ones, load(x[0:])^load(y[0:]), load(x[8:])^load(y[8:]))
		twosB, ones = csa(ones, load(x[16:])^load(y[16:]), load(x[24:])^load(y[24:]))
		foursA, twos = csa(twos, twosA, twosB)
		twosA, ones = csa(ones, load(x[32:])^load(y[32:]), load(x[40:])^load(y[40:]))
		twosB, ones = csa(ones, load(x[48:])^load(y[48:]), load(x[56:])^load(y[56:]))
		foursB, twos = csa(twos, twosA, twosB)
		eights, fours = csa(fours, foursA, foursB)
		total += uint64(bits.OnesCount64(eights))
	}
	return 8*total + 4*uint64(bits.OnesCount64(fours)) +
		2*uint64(bits.OnesCount64(twos)) + uint64(bits.OnesCount64(ones))
}

// onesBlocks counts the set bits of the first len(a)&^63 bytes of a.
func onesBlocks(a []byte) uint64 {
	n := len(a) &^ 63
	a = a[:n]
	var ones, twos, fours, twosA, twosB, foursA, foursB, eights uint64
	var total uint64
	for i := 0; i < n; i += 64 {
		x := (*[64]byte)(a[i : i+64])
		twosA, ones = csa(ones, load(x[0:]), load(x[8:]))
		twosB, ones = csa(ones, load(x[16:]), load(x[24:]))
		foursA, twos = csa(twos, twosA, twosB)
		twosA, ones = csa(ones, load(x[32:]), load(x[40:]))
		twosB, ones = csa(ones, load(x[48:]), load(x[56:]))
		foursB, twos = csa(twos, twosA, twosB)
		eights, fours = csa(fours, foursA, foursB)
		total += uint64(bits.OnesCount64(eights))
	}
	return 8*total + 4*uint64(bits.OnesCount64(fours)) +
		2*uint64(bits.OnesCount64(twos)) + uint64(bits.OnesCount64(ones))
}

// partial packs the 0 to 7 bytes of p into a word. The byte order is
// arbitrary but depends only on len(p), so equal-length inputs line up.
func partial(p []byte) uint64 {
	var w uint64
	n := len(p)
	if n&4 != 0 {
		w = uint64(binary.LittleEndian.Uint32(p))
		p = p[4:]
	}
	if n&2 != 0 {
		w = w<<16 | uint64(binary.LittleEndian.Uint16(p))
		p = p[2:]
	}
	if n&1 != 0 {
		w = w<<8 | uint64(p[0])
	}
	return w
}
