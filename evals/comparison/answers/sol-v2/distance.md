I’d ship the implementation in distance.go. It compares eight 64-bit words per iteration, counts the longer input’s suffix against implicit zero bytes, and handles equal inputs of 8–15 bytes with two word reads per input. It uses only the standard library and preserves the API, overlap support, and input immutability.

| Supplied benchmark | Original | Shipped | Speedup |
|---|---:|---:|---:|
| Tiny | 27.4 ns ±11% | 6.62 ns ±14% | 4.1× |
| 4 KiB | 7.75 µs ±6% | 461 ns ±8% | 16.8× |
| Uneven | 81.1 µs ±7% | 5.18 µs ±14% | 15.7× |
| Stream, 32 MiB per input | 73.5 ms ±11% | 5.90 ms ±11% | 12.5× |

These are medians with benchstat’s 95% confidence intervals from ten interleaved runs per version, pinned to one AMD EPYC 7543 core with `GOMAXPROCS=1` on Go 1.27.1. The supplied benchmarks are unchanged. All four cases now report **0 B/op and 0 allocs/op**. Benchmark results

The original 4 KiB profile attributed about 88% of CPU samples to `Distance` and its byte popcount. Fusing XOR and popcount removed the scratch buffer and extra scans. In the follow-up comparison, the single-word loop took 1.03 µs for 4 KiB and 13.5 ns for tiny inputs, roughly twice the shipped loop’s times. Carry-save counting showed no clear advantage. The read-only XOR reference took 258 ns for 4 KiB, 2.21 µs for uneven inputs, and 4.63 ms for the stream. The shipped loop was about 1.8×, 2.3×, and 1.2× those times, respectively. Architecture-specific SIMD remains unmeasured.

The differential tests cover every length pair through 80 bytes, unaligned and overlapping slices, input immutability, and larger uneven inputs. Native tests, the race detector, vet, and tests with POPCNT disabled passed. Linux arm64 and 386 cross-compiles passed. Go 1.24 runtime verification remains open because the sandbox blocked the toolchain download.

To reproduce, build the original and current trees with `go test -c` as `old.test` and `new.test`, then run:

```sh
GOMAXPROCS=1 taskset -c 2 sh "$SKILL_DIR/scripts/compare.sh" \
  ./old.test ./new.test '^BenchmarkDistance$' 200ms
```