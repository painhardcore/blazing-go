I'm not changing anything. The current `Total` already runs at the speed of the fastest standard-library code for this job, so there's no faster version to ship.

**Where the time goes.** The CPU profile of `BenchmarkTotal` puts 95.6% of the time in `countbody`, the AVX2 assembly behind `bytes.Count`. `Total` and `Count` themselves take about 1.3%, and there are no allocations.

**Baseline.** About 26 µs per 1 MiB, roughly 40 GB/s, with 0 allocations (AMD EPYC 7543, Go 1.27.1, 4 CPUs, not pinned).

**The floor.** I ran each case 10 times in fresh processes, alternating between the two:

| Case | median ns/op | range |
|---|---|---|
| `Total` (original) | ~26,240 | 25,000–31,750 |
| One `bytes.Count` over the same 1 MiB stored contiguously | ~24,870 | 23,630–28,450 |
| `bytes.Count` on each block, without the last-byte check | ≈ `Total` | 25,550–29,050 (6 runs) |

- **The gap is about 5% and within noise.** The ranges overlap, so it isn't a measurable difference.
- **The last-byte check costs nothing.** Running `bytes.Count` on each block alone is as fast as `Total`.
- **The small remainder comes from the block layout.** The assembly kernel has a fixed startup cost and runs once per block (33 times here). You can't avoid that because the blocks are separate slices.

**Alternative I tried: counting 8 bytes at a time in plain Go** (`binary.LittleEndian.Uint64` plus a zero-byte test and `bits.OnesCount64`). It matched the original on 20,000 random inputs, including random binary bytes, but ran at about 3.4 GB/s, roughly 10× slower than the original. I dropped it.

**What I didn't ship:**
- **Merging blocks that sit next to each other in memory into one `bytes.Count` call.** That would need `unsafe`. It would also only help this benchmark's layout, not genuinely separate blocks. The best possible gain is about 5%, which is within noise.
- **Splitting the work across goroutines.** At 40 GB/s the data is already being read about as fast as memory delivers it, and adding goroutines to a library breaks the rule of not starting work the caller didn't ask for.
- **Build-level options** (Go version upgrade, PGO): not worth trying. Nearly all the time is in hand-written assembly, which neither affects.

**Where to look instead.** Since `Total` can't go meaningfully faster, cut how much it's asked to do. If the importer calls `Total` more than once on the same blocks, or counts them right after another full pass over them, count during that pass or cache the result. Also check whether `Total`'s share of the importer profile is just the cost of reading the data; at this speed it probably is.

**One cleanup for you.** The experiment file `floor_test.go` is still in your working tree, untracked, because the move out of the repo was declined. Delete it: `rm floor_test.go`. The tracked files are unchanged and `go test .` passes.

**To reproduce:**
```sh
go test -c -o /tmp/tmp.KOtkugPYMv/old.test .
/tmp/tmp.KOtkugPYMv/old.test -test.run='^$' -test.bench='^BenchmarkTotal$' -test.benchmem -test.count=5 -test.cpuprofile=/tmp/tmp.KOtkugPYMv/cpu
go tool pprof -top /tmp/tmp.KOtkugPYMv/old.test /tmp/tmp.KOtkugPYMv/cpu
sh /tmp/tmp.KOtkugPYMv/floorcmp.sh   # needs ref.test, built with floor_test.go in the package
```

I only measured on amd64 with AVX2. On arm64 or other platforms `bytes.Count` uses different assembly, and machines without AVX2 fall back to slower code. Those results should look similar but weren't checked.
