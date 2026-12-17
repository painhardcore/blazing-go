**I would ship no change.** `Total` is already within about 5% of the fastest standard-library primitive, so I left the code as it was. The working tree is clean.

**Why `Total` shows up in the profile.** It is the importer's actual work. In a 2 s CPU profile of `BenchmarkTotal`, 95% of the time is in `countbody` (via `bytes.Count`). That is the stdlib's SIMD assembly for counting one byte. Another 2% is `Count` itself, and the rest is runtime noise.

**Measurements** (AMD EPYC 7543, 4 procs, Go 1.27.1, 1 MiB in 33 blocks of about 32 KiB):

| Case | Time per op | Throughput | Allocations |
| --- | --- | --- | --- |
| Current `Total`, 8 runs | 24.5–26.6 µs (median about 25.5 µs) | about 41 GB/s | 0 B, 0 allocs |
| Floor: one `bytes.Count` over the same 1 MiB as a single buffer, 6 runs | 23.5–24.2 µs (median about 23.9 µs) | about 44 GB/s | none |

The floor reads the same bytes with the same kernel, so it is the best this machine can do. The current code is about 5% above it. That gap is the cost of 33 separate `bytes.Count` calls plus the trailing-byte check on each block. It is a few tens of nanoseconds per block.

**Alternatives I did not try:**
- **Merging blocks:** blocks are independent and a record never spans them. Concatenating would cost a copy, which is far more than the 1.4 µs gap.
- **Hand-written word-at-a-time counting:** it would be slower than the AVX2 kernel, so I didn't write it.
- **Parallel counting:** this would need goroutines in library code, which the skill rules out. It also wouldn't help here: at 41 GB/s the work is memory-bandwidth bound.

**Unchecked:**
- I ran only on amd64. On other architectures `bytes.Count` is also assembly-backed on arm64, but I didn't measure it.
- I didn't run `benchstat` or `compare.sh`, since there was no candidate to compare.
- I tested only the benchmark's input: 65-byte rows in blocks of about 32 KiB. Very small blocks would show more per-call overhead, but I didn't measure that. For an importer that sends many tiny blocks, I'd benchmark that shape before trying anything.

**If the profile still looks too hot:** the lever is outside this package. Count the records once at ingest, or avoid re-scanning blocks that were already counted. Making the scan itself faster has no room left.
