//go:build !amd64 || purego || race || msan || asan

package records

import "bytes"

func countLF(block []byte) int {
	return bytes.Count(block, []byte{'\n'})
}
