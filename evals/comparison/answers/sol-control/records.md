I’d ship the allocation-free byte scan with the AVX2 fast path. On the unchanged `BenchmarkTotal`, it was **23× faster than the original** and used **25% less time than the `bytes.Count` path**.

| Implementation | Median time | Bytes/op | Allocations/op |
|---|---:|---:|---:|
| Original | 442.9 µs | 1,352,496 | 66 |
| `bytes.Count` path | 25.2 µs | 0 | 0 |
| Shipped implementation | 19.0 µs | 0 | 0 |

Medians are from seven runs pinned to one core on an AMD EPYC 7543 with Go 1.27.1.

Each nonempty block contributes one record plus one for every LF before its final byte. That rule preserves empty records, unterminated records, and binary data. Tiny blocks use a scalar loop. Larger blocks use `bytes.Count`, with a batched AVX2 scan for inputs of at least 1 KiB when the CPU and OS support it. Record counting · AVX2 dispatch

The public API and Go 1.24 minimum are unchanged, and there are no external dependencies. Default and portable tests passed on Go 1.24.0 and Go 1.27.1. Race tests and vet passed, and the test binary cross-compiled for Linux arm64 and 386.