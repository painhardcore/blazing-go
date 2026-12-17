I would not ship a change to `records.go`. The current code is already close to the best this approach can do, and I measured no gain from the alternatives I tried.

**What the code does now**

`Count` calls `bytes.Count(block, '\n')`. For a one-byte separator, the standard library dispatches that to a SIMD kernel. `Total` is a loop over blocks, with zero allocations.

**Measurements** (AMD EPYC 7543, 1 MiB of log-like data in about 33 blocks, 3 runs of the repo benchmark):

| Variant | ns/op | Throughput |
|---|---|---|
| Current `Total` (repo benchmark) | ~25,400–26,100 | ~40–41 GB/s |
| Same logic with the per-block call inlined | ~25,200–25,400 | ~41.2–41.7 GB/s |
| Hand-written 8-byte SWAR counter | ~570,000–615,000 | ~1.7–1.85 GB/s |

- Inlining the per-block helper makes no difference. The compiler already handles it, and the time is in the SIMD scan.
- A portable SWAR loop is about 24x slower than `bytes.Count`. Rejected.
- Both variants agree with the current code on the edge cases I tested: nil and empty blocks, unterminated final records, LF-only blocks, and non-UTF-8 bytes.
- Tests pass on the unmodified repo (`TestTotal` plus the benchmark).

At roughly 40 GB/s, a 1 MiB block is already in cache, so there is little left to remove from this function.

**Why the profile may still show `Total`**

I can't see the importer, so these are hypotheses to check:
- **Cold data.** If the blocks come from disk or DRAM, the cost is memory bandwidth on first touch. A faster counting loop can't fix that. The fix would be upstream: read in larger chunks, or count while the data is being read.
- **Many small calls.** If the importer calls `Total` on many tiny slices, per-call overhead matters more than the scan. Batching the blocks into one `Total` call would help there.
- **Attribution.** Inlined frames can make a profile point at `Total` when the work is really in the caller's I/O or decoding.

To settle it, run `go tool pprof -top` and `-list 'records\.'` on the importer's profile, and record how many calls and how many bytes per call. If you point me to the importer, I can check which of these it is.

**If the importer has huge inputs and is CPU-bound on this function**, the only remaining in-package lever is splitting large inputs across goroutines. That is stdlib-only and keeps the API, but it adds overhead and only pays off for hundreds of MB, so I'd want the profile first.

I made no repo changes and committed nothing. The experiment lives in `/tmp/exp`, outside the repo.
