I’d ship the existing `records.Total`. On the supplied 1 MiB benchmark, Go’s AVX2 `bytes.Count` scan accounted for 96.8% of CPU samples. Calling `bytes.Count` directly on the same blocks, with record-boundary handling omitted, was only 2% faster by median in the matched benchmark. That difference was within the observed spread.

| Implementation | Median on `BenchmarkTotal` | Allocations |
|---|---:|---:|
| Current | 25.66 µs ± 7% | 0 B/op, 0 allocs/op |
| Count one record plus the LFs before each nonempty block’s final byte | 25.39 µs ± 6% | 0 B/op, 0 allocs/op |

The comparison used 10 interleaved, CPU-pinned runs per build at 500 ms per sample. Benchstat found no measurable difference (`p=0.853`). The rewrite was 19% faster on synthetic 7-byte blocks. A `bytes.IndexByte` loop took about 6× as long as the current implementation on the 1 MiB fixture. Baseline samples · Rewrite samples

The package tests passed. Both alternatives matched the original on 10,000 randomized block lists and on boundary cases covering empty blocks, binary data, and LF placement. The differential tests also passed under `-race`. Measurements used the package fixture as a proxy for the importer and cover Go 1.27.1 on Linux/amd64, AMD EPYC 7543.

To reproduce the baseline from the package directory:

```sh
d=$(mktemp -d)
go test -c -o "$d/records.test" .
taskset -c 2 "$d/records.test" -test.run='^$' -test.bench='^BenchmarkTotal$' \
  -test.benchmem -test.benchtime=2s -test.cpuprofile="$d/cpu"
go tool pprof -top "$d/records.test" "$d/cpu"
```