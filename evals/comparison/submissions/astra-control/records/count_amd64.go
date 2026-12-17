//go:build !purego && !race && !msan && !asan

package records

var useAVX2 = hasAVX2()

func hasAVX2() bool

// countAVX2 requires 1 to 255 complete 128-byte chunks and AVX2 support.
//
//go:noescape
func countAVX2(b []byte) int

func countLF(b []byte) int {
	n := 0
	if useAVX2 {
		// Each byte lane counts one position per chunk. Reduce before
		// the 256th chunk so even a block of only LFs cannot overflow.
		for len(b) >= 1024 {
			size := min(len(b)/128, 255) * 128
			n += countAVX2(b[:size])
			b = b[size:]
		}
	}
	return n + countLFPortable(b)
}
