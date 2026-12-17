//go:build amd64.v2

package fingerprints

// useCSA is false when GOAMD64 is v2 or higher: bits.OnesCount64 compiles
// to a bare POPCNT, and the word loop beats the carry-save kernels.
const useCSA = false
