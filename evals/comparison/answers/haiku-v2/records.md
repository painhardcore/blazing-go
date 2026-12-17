## Ship: `records.go` with `Count` rewritten on `bytes.Count`, plus a short-block loop in `Total`

`Total` drops from about 1.05 ms to 25.5 ms... no, to **25.5 µs** per 1 MiB on `BenchmarkTotal`, with allocations going from 66 to 0. Time saved is about 97.6%, a speedup of roughly 41x. The floor (one `bytes.Count` pass over the same bytes) is 24.9 µs, so the gap is inside noise.

I'd recommend this as "roll out", since the API, semantics and dependencies are unchanged. The one caveat is the Go 1.24 check, which I haven't run (see below).

### Bottleneck and evidence
- The original `Count` copies each block into a string (`string(block)`) and then calls `strings.Split`, which allocates a slice of substrings. Just to count LF bytes.
- Profile: about 30% of CPU is in `strings.genSplit`, and `memmove` plus GC (`futex`, `madvise`, scan) make up most of the rest. Allocations are about 4 GB over the profiling run, 1.29 MiB and 66 allocs per op, and 8192 allocs per op on the tiny-block case.
- Semantics reduce to: for a non-empty block, the count is the number of LF bytes, plus one if the block doesn't end in LF. An empty block counts 0. I checked this against the original by hand and with randomized tests.

### Measured results (interleaved, 10 samples each, benchstat, 200 ms)

| Case | Original | Shipped | Change |
|---|---|---|---|
| `Total` (BenchmarkTotal shape) | 1053 µs ±28% | 25.5 µs ±8% | −97.6% |
| Tiny blocks (4096 × 2 B) | 346 µs ±11% | 14.3 µs ±16% | −95.9% |
| Uneven blocks | 1198 µs ±33% | 26.3 µs ±4% | −97.8% |
| Binary data | 735 µs ±16% | 25.3 µs ±5% | −96.6% |
| Burst of newlines | 25.4 ms ±25% | 25.4 µs ±2% | −99.9% |
| Floor (`bytes.Count`, 1 MiB) | 24.9 µs ±7% | — | ~ |

Allocations went from 66 (or 8192 on tiny blocks) to 0 on every case. The original's spread is large because of GC; the shipped version is steady. The numbers are from a run that wasn't pinned to one core (see below).

### Competing candidates and why they lost
- **A: `bytes.Count` only, no tiny-block path.** Same speed as the shipped version on large blocks, but tiny blocks take about 44 µs, so ~3x slower there. Lost on the tiny case.
- **C: short-block branch inside `Count`.** Cleaner, because the rule lives in one place, but it adds a call layer per tiny block. Tiny time went to 26 µs. Lost.
- **SWAR: 8-byte words with `encoding/binary` and `math/bits.OnesCount64`.** About 300 µs per MiB, roughly 3.5 GB/s, against 40 GB/s for `bytes.Count`, which uses the standard library's SIMD kernel. Lost by about 12x.
- **Shipped (D): `Count` on `bytes.Count`, with a short-block loop inlined in `Total`.** Matches the fastest tiny-block variant (B) and is the same speed on the other cases, but keeps one definition of `Count`.

### Not tried, and expected gain
- Hand-written assembly. Excluded by "standard library only", and `bytes.Count` is already SIMD, so the remaining gain is at most the ~8% gap to the floor, within noise.
- Parallelism. Out of scope for a single-core target.
- PGO and build flags. Not needed for this change.

### Correctness checks
- `gofmt -l` is clean. `go vet` passes on amd64 and arm64.
- `go test -race` passes. `GOMAXPROCS=1 go test` passes. The GOARCH=386 test binary builds.
- Differential tests in `records_extra_test.go` compare `Count` and `Total` against the original `strings.Split` implementation, kept as `countRef`. They cover edge cases (nil, empty, a lone `\n`, `\r\n`, NUL and 0xff bytes), 20,000 random blocks of up to 300 bytes, and 2,000 random block sets. All match.
- `BenchmarkTotal` in `records_test.go` is unchanged, and so is the existing `TestTotal`.

### Changes
- `records.go`: `Count` uses `bytes.Count`; `Total` has an inlined byte loop for blocks under 32 bytes. Import changes from `strings` to `bytes`.
- `records_extra_test.go` (new): the oracle tests plus the named-shape benchmarks (`TotalTiny`, `TotalUneven`, `TotalBinary`, `TotalBurst`) and a floor benchmark (`FloorCountNewline`).
- Nothing committed.

### Reproduce
```sh
cd records/work
go test -overlay /tmp/blazing-records/overlay-old.json -c -o /tmp/blazing-records/old.test .   # original records.go
go test -c -o /tmp/blazing-records/new.test .
sh <skill-dir>/scripts/compare.sh /tmp/blazing-records/old.test /tmp/blazing-records/new.test '^Benchmark(Total|FloorCountNewline)' 200ms
```

### Not checked
- **Pinning.** I couldn't pin the runs with `taskset` in this environment, so the benchmark runs weren't pinned to a single core. The code is serial, so it uses one core either way, but the numbers come from a shared machine with GOMAXPROCS=4.
- **Go 1.24.** `go.mod` says 1.24, but the toolchain here is Go 1.27.1. Nothing in the new code needs a newer version, but I haven't built it with 1.24.
- **Platforms.** I didn't run anything on 386 or arm64, only compile or vet them. Benchmarks ran only on amd64 (AMD EPYC 7543). I haven't tested macOS or Windows.
