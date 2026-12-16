I’d ship the direct byte scan. The supplied `BenchmarkTotal` is **19.4× faster** on one core, and allocations fell from **66 to zero**.

A nonempty block contributes one record plus one for each LF before its final byte. That lets `Count` use `bytes.Count` directly on the block and return immediately for blocks of zero or one byte. It preserves empty records, unterminated records, arbitrary binary bytes, and independent block boundaries.

| Benchmark | Original | Ship | Speedup |
|---|---:|---:|---:|
| `BenchmarkTotal` | 484.22 µs ± 5% | 24.98 µs ± 17% | 19.4× |
| Tiny blocks | 19.49 µs ± 13% | 1.56 µs ± 50% | 12.5× |
| Binary blocks | 340.29 µs ± 4% | 24.91 µs ± 16% | 13.7× |

These are medians and benchstat confidence intervals from 10 interleaved runs per build on one pinned AMD EPYC 7543 core. The original spent 67% of sampled CPU time in `strings.Split`. The new profile spent 99% in the standard-library byte-counting kernel. On the supplied workload, raw LF counting took 24.10 µs versus 24.47 µs for `Total` in the same run, a gap within measurement spread. The one-byte shortcut improved tiny-block time by 21–28% over the plain byte scan. A longer scalar shortcut showed no clear additional gain.

`BenchmarkTotal` was verified byte-for-byte. Differential tests against the original splitter, race tests, and `go vet` passed on Go 1.27.1. Linux/arm64 and Linux/386 cross-compiled. Go 1.24 and runtime behavior on those two architectures remain unverified.

```sh
GOMAXPROCS=1 taskset -c 2 go test -run='^$' \
  -bench='^Benchmark(Total.*|LFScan)$' -benchmem -count=10 -benchtime=200ms
```