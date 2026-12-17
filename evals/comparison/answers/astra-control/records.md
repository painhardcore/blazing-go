Implemented a **23.3× speedup** for `Total` with zero allocations. The public API, Go 1.24 minimum, and `BenchmarkTotal` are unchanged.

### Benchmark results

Median of five runs pinned to one CPU core, AMD EPYC 7543, Go 1.27.1.

| Implementation | Time/op | Throughput | Allocations/op |
|---|---:|---:|---:|
| Original | 464.3 µs | 2.26 GB/s | 66 |
| Portable `bytes.Count` | 24.8 µs | 42.22 GB/s | 0 |
| **Final AVX2** | **19.9 µs** | **52.60 GB/s** | **0** |

### What I'd ship

- Count LF bytes before the final byte, then add one for every nonempty block. This preserves empty records, unterminated records, and binary data without splitting or copying.
- Use an AVX2 assembly loop for large blocks on supported amd64 CPUs. It reduces runtime by another 20% over `bytes.Count`.
- Use the standard library's `bytes.Count` for small inputs and unsupported CPUs. No external dependencies.

The assembly adds maintenance complexity, but the measured improvement justifies it for this performance-sensitive importer.

### Verification

Passed native tests, portable fallback tests, race detection, `go vet`, and arm64 cross-compilation. Added boundary tests covering tiny blocks, binary data, unaligned slices, and counter overflow.

Go 1.24 compatibility was preserved by design, although only Go 1.27.1 was available for local execution.