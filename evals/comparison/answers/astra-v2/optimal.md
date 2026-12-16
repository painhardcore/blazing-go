**I’d ship the existing implementation unchanged.** `Total` is already running within measurement noise of the standard library’s optimized byte-counting kernel. I found no reproducible speedup worth shipping.

### Benchmark results

Using the supplied 1 MiB benchmark, pinned to one CPU, with 10 samples per implementation:

| Implementation | Time/op | Throughput | Allocs/op |
|---|---:|---:|---:|
| Original `Total` | 25.22 µs ±3% | 38.72 GiB/s | 0 |
| Optimized candidate | 25.37 µs ±7% | 38.49 GiB/s | 0 |
| Raw `bytes.Count` reference | 25.47 µs ±2% | 38.34 GiB/s | 0 |

Benchstat found no significant difference between the original and candidate (`p=0.280`).

### What I tried

The CPU profile attributed **95% of CPU samples** to `countbody`, the standard library’s SIMD-optimized byte counter. `Total` itself accounted for less than 1% directly.

I tested simplifying `Count` to eliminate the final-byte check:

```go
func Count(block []byte) int {
    if len(block) == 0 {
        return 0
    }
    return 1 + bytes.Count(block[:len(block)-1], lf)
}
```

Every nonempty block contributes one record, plus one for each LF before its final byte. This preserves semantics and allows compiler inlining, but the measured improvement disappeared on repeat testing.

### Verification

- Existing tests passed.
- 1,000 randomized differential cases passed, including binary data, empty blocks, consecutive newlines, overlapping slices and input immutability.
- Both implementations allocate zero bytes per operation.

Measured on Go 1.27.1, Linux/amd64, AMD EPYC 7543. Other CPUs and Go versions remain untested.

Reproduce the baseline with:

```sh
taskset -c 2 go test -run='^$' -bench='^BenchmarkTotal$' \
    -benchmem -benchtime=400ms -count=10
```

### Where I’d look next

The meaningful opportunity is in the importer. If it already scans these bytes while parsing, counting records during that pass could eliminate an entire additional scan, potentially saving around 25 µs per MiB on this workload. The importer wasn't present in this workspace, so that remains unverified.

**No repository changes were made.** The current implementation is simple, allocation-free, and already at the measured practical floor.