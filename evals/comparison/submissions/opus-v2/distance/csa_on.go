//go:build !amd64.v2

package fingerprints

// useCSA selects the Harley-Seal carry-save kernels for long inputs. They
// call bits.OnesCount64 once per 16 words, which pays off where it is not a
// single unconditional instruction: amd64 below GOAMD64=v2 checks for
// POPCNT at run time on every call, and some targets count in software.
const useCSA = true
