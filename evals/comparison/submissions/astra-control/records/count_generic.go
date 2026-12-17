//go:build !amd64 || purego || race || msan || asan

package records

func countLF(b []byte) int {
	return countLFPortable(b)
}
