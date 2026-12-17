I’d ship the updated distance.go. It makes 4 KiB comparisons **15.9× faster** on the test machine, with zero allocations across all four supplied benchmarks.

### Benchmark results

Median of five alternating runs, pinned to one CPU core on an AMD EPYC 7543, using Go 1.27.1.

| Case | Original | Updated | Speedup |
|---|---:|---:|---:|
| Tiny (13 B) | 27.58 ns | 6.59 ns | 4.2× |
| Page (4 KiB) | 7.33 µs | 460 ns | **15.9×** |
| Uneven | 78.41 µs | 5.34 µs | 14.7× |
| Stream (32 MiB) | 77.78 ms | 4.58 ms | 17.0× |

### Why this implementation

- Eliminates the temporary XOR buffer and its allocation.
- Processes 64-byte blocks using eight `bits.OnesCount64` operations.
- Counts unmatched bytes directly, preserving zero-padding semantics.
- Uses two overlapping word reads for equal-length inputs of 8–16 bytes, avoiding the slower byte loop.
- Uses only portable standard-library Go, without `unsafe`, assembly, or goroutines.

The API and input contract are unchanged. The supplied benchmarks are untouched.

### Verification

Added distance_edges_test.go covering overlapping inputs, unequal lengths, block boundaries, nil slices, and input immutability.

Tests and `go vet` passed on amd64, including tests with hardware population counting disabled. Arm64 and 386 cross-compilation succeeded. The environment blocked execution of the 386 binary. Go 1.24 compatibility is preserved by construction, although the installed toolchain was Go 1.27.1.