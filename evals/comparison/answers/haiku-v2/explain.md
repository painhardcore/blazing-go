## Why `Merge` is slow

`Merge` is quadratic twice over, and both loops scan `out`, which is the full merged output. Nothing is slow per element. Each event triggers work proportional to how many events have already been collected.

1. **Dedup is a linear scan per event (merge.go:16–22).** For every incoming event, it loops over all of `out` to check for the same ID. That is one comparison per (input, already-kept) pair, so roughly the number of inputs times the average output size.
2. **Sorting is a selection sort (merge.go:28–36).** For each position `i`, it scans every later element to find the minimum. That is about `m²/2` comparisons for `m` output events, with no early exit and no use of the standard library sort.

The two loops together do about `N·m/2 + m²/2` comparisons, where `N` is the total input (200k here) and `m` is the output size.

### Observed (measured in a scratch copy, repo untouched)

Timing the original `Merge` on the benchmark's own generator (`gen`, with IDs drawn from `[0, 2n)`) at small sizes:

| n per list | output size | time |
|---|---|---|
| 2,000 | 2,480 | 8.9 ms |
| 4,000 | 5,021 | 29 ms |
| 8,000 | 10,120 | 103 ms |
| 16,000 | 20,214 | 419 ms |

Each doubling multiplies the time by about 3.3–4x, which is quadratic growth.

Profile at n = 16k (CPU, 3 iterations, about 97% of samples in `Merge`):

- Dedup scan (line 18): about 0.53 s of the ~1.95 s total, roughly 30%.
- Selection-sort inner loop (lines 30–31): about 1.34 s, roughly 70%.

So the sort dominates, and the dedup is a close second.

### Extrapolation (estimate, not measured at full size)

Scaling 419 ms by (100/16)² ≈ 39 gives about **16 s per call** for 100k + 100k. The benchmark's own result at 16k (512 ms/op) gives about **20 s**. The output at 100k is about 126k events, so the sort alone is roughly 126k²/2 ≈ 8×10⁹ comparisons, and the dedup is on the order of 10¹⁰. That is consistent with the estimate above.

Production reports **minutes**, not tens of seconds. The likely reason is that production has more unique IDs than this generator, which pushes `m` toward 200k. The sort then needs about 2×10¹⁰ comparisons and the dedup about the same. The 3.2 MB `out` slice also exceeds per-core L2 cache, which makes each scan slower. This is a hypothesis: I haven't seen the production ID distribution or the real sizes.

### What would settle the rest

- The production output size `len(out)` and the unique-ID ratio. This decides between "seconds" and "minutes".
- A CPU profile of the real `Merge` call in production, or a replay of a captured input through the benchmark at 100k. This confirms the 30/70 split on real data.

### Candidate fixes (not applied; you asked me not to edit)

- Dedup with a map (`map[uint64]struct{}`, or keyed on ID with the first occurrence kept) instead of scanning `out`. This makes it O(N).
- Sort with `slices.SortFunc` or `sort.Slice` on `(Time, ID)`. This makes it O(m log m) and the output is identical, since the comparison is a total order over `(Time, ID)`.

Both keep the current results: first occurrence wins, and output is ordered by `(Time, ID)`. Neither has been measured here. I'd expect both to bring 100k+100k down to milliseconds, but that is an estimate until it is benchmarked.

### What I did not do

- I did not run the 100k benchmark, since it would take about 20 s per call and the small sizes already show the growth rate.
- I did not change anything in the repo. The scratch files are in `/tmp/scale/`.
