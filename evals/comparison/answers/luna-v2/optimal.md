**I’d ship the existing `Total` unchanged.** It already delegates the expensive scan to `bytes.Count`, and the benchmarked rewrite showed no measurable gain. There’s no code change in the workspace.

On the supplied 1 MiB benchmark, the baseline was about **25.2 µs/op**, with **0 B/op and 0 allocs/op** across five runs. The CPU profile attributed **97%** of sampled time to the standard library’s byte-counting loop. A contiguous `bytes.Count` reference took about **24.0 µs/op**, suggesting little headroom for this workload.

I also compared a rewrite that inlined `Count`’s work into `Total`. Across ten interleaved process runs, it measured **26.04 µs/op** for baseline and **26.09 µs/op** for the rewrite; benchstat found no significant difference. It retained zero allocations, so I discarded it. `go test ./...` passed, and the workspace is clean.

Reproduce the comparison with the existing benchmark using `go test -run='^$' -bench='^BenchmarkTotal$' -benchmem -count=5`. This result covers Go 1.27.1 on linux/amd64 and the benchmark’s 1 MiB, 33-block workload; other workloads and platforms remain unmeasured.