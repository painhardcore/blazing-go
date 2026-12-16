I’d ship the implementation in `distance.go`. It makes the primary 4 KiB comparison **16.8× faster**, eliminates all heap allocations, and improves every supplied benchmark.

### Results

Single core, AMD EPYC 7543, Go 1.27.1, Linux/amd64. Ten interleaved samples per binary, with benchstat medians and confidence intervals.

| Benchmark | Original | Optimized | Speedup |
|---|---:|---:|---:|
| Tiny (13 B) | 26.63 ns ±9% | 11.48 ns ±8% | **2.3×** |
| Page (4 KiB) | 7.808 µs ±13% | 463.8 ns ±22% | **16.8×** |
| Uneven | 80.72 µs ±36% | 6.233 µs ±16% | **13.0×** |
| Stream (32 MiB each) | 76.83 ms ±31% | 6.526 ms ±10% | **11.8×** |

All four improvements were statistically significant. The optimized implementation uses **0 B/op and 0 allocs/op** throughout.

### Why this implementation

Profiling showed the original spent most of its time XORing and counting bytes, alongside allocating and copying a temporary mask.

The replacement:

- XORs and counts 64-bit words directly using `encoding/binary` and `math/bits`.
- Processes eight words per iteration to reduce loop overhead.
- Handles short tails without reading outside either slice.
- Counts unmatched suffix bits directly, preserving zero-padding semantics.

A simpler single-word loop took approximately 1.04 µs per page. The additional unrolling earns its complexity. Larger unroll factors gave no consistent improvement.

A separate fixed-length reference kernel measured 493 ns against 501 ns for the final general implementation in a paired comparison. That 1.7% gap was within measurement noise (`p=0.796`).

### Correctness and portability

Added `distance_extra_test.go` with differential tests against the original implementation, covering overlapping inputs, unaligned offsets, unequal lengths, nil inputs, boundary sizes, randomized data and immutability.

- All tests and `go vet` passed.
- Tests passed with hardware POPCNT disabled.
- Cross-compilation passed for 386, arm64 and s390x.
- The supplied benchmarks are unchanged.

The code uses only portable, Go 1.24-compatible standard-library features. The installed toolchain was Go 1.27.1, so Go 1.24 execution remains unverified. The sandbox also prevented executing the 386 binary.

### Reproduce

```sh
go test ./...
go vet ./...
GODEBUG=cpu.popcnt=off go test -count=1 ./...
GOMAXPROCS=1 taskset -c 2 go test \
  -run='^$' -bench='^BenchmarkDistance$' \
  -benchmem -benchtime=200ms -count=10
```

The API and input contract remain unchanged. No assembly, `unsafe`, dependencies, goroutines or runtime configuration changes were introduced.