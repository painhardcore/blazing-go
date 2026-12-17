## Ship: nothing. Keep `records.go` as it is.

`Total` is already at the standard-library floor on this machine. A faster version would need hand-written assembly, and I don't expect it to win by much. The repo is unchanged; all experiments ran in `/tmp/blazing-bench`.

**Bottleneck.** The CPU profile is 95% in `countbody`, the stdlib AVX2 kernel behind `bytes.Count`. Overhead in `records.Count` and `Total` is negligible, and there are zero allocations.

**Baseline** (original test binary, 1 MiB split into 33 blocks of 32,749 bytes, 5 runs): median 25.6 µs/op, range 24.5–26.3 µs, about 41 GB/s, 0 allocs.

**Floor.** One `bytes.Count` over the same 1 MiB as a single buffer runs 24.5–28.7 µs (median about 25.5 µs). The gap to `Total` is within noise, so there is no per-block overhead worth removing at this block size.

**Competing candidates** (same bytes, scratch copy, output checked against `bytes.Count`):

| Candidate | Result | Verdict |
| --- | --- | --- |
| SWAR 8-byte popcount, stdlib only | about 312 µs, about 3.4 GB/s | 12× slower; rejected |
| Branchless or plain byte loop, short blocks (hybrid: `bytes.Count` only for blocks ≥ 64 B) | 16 B blocks: 1.1–1.2 GB/s vs 1.4 GB/s current; uneven 1–200 B: 4.3 GB/s vs 5.5 GB/s | Loses |
| Same hybrid, 64 B blocks | 5.6–6.3 GB/s vs 4.5–5.9 GB/s | Overlapping ranges; not a win beyond noise |
| Same hybrid, 256 B and 4 KiB blocks | Overlapping ranges | No difference |

**Where the time goes at other sizes.** The kernel runs at about 40 GB/s for cache-resident buffers (32 KB and 1 MiB). At 64 MiB it drops to about 10–12 GB/s, so large inputs are limited by memory bandwidth. At 16-byte blocks, per-call overhead of `bytes.Count` is about 11 ns per block. That is the only soft spot I found, and no pure-Go alternative beats it beyond noise.

**Arithmetic.** At 24 ps/byte in cache, a 1 GB scan costs about 25 ms of CPU, and it is linear in bytes.

**Where the real lever is (hypothesis, not verified).** The importer's code isn't in this repo, so I can't see its call pattern. If `Total` runs over data that was just read, counting during the read would remove the second pass. If the same blocks are counted repeatedly, caching the result removes the scan. Either would beat any kernel change here. Measuring the importer's block-size distribution and call count would settle which one applies.

**Commands run**
- `go test -c -o /tmp/blazing-bench/old.test .` then `old.test -test.run=XXX_NONE -test.bench=BenchmarkTotal -test.benchmem -test.count=5`
- Same with `-test.cpuprofile`, analysed with `go tool pprof -top`
- Scratch experiments in `/tmp/blazing-bench/exp` (`floor_test.go`, `small_test.go`, `hybrid_test.go`)
- In the repo: `go vet ./...` and `go test -count=1 ./...` both pass

**Not done**
- I didn't run `scripts/compare.sh`, because no candidate was ready to ship. The comparisons above were run by eye on the printed ranges, not with benchstat.
- I didn't try hand-written AVX2 or AVX-512 counting. Expected gain is small for cache-resident data and about zero for memory-bound data.
- `git status` was blocked by the approval prompt, so I have not re-confirmed the repo is clean with git. I never wrote to it.
- Not checked: other CPUs (no AVX2, or arm64, where `bytealg` differs), other Go versions, and GOMAXPROCS. `Total` is single-threaded, so GOMAXPROCS shouldn't matter unless the importer parallelises it.
