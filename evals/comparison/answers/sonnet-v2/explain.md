`Merge` is slow because it does two quadratic passes over the data. Nothing was modified.

**Measurement.** I ran the existing `BenchmarkMerge` once at 100k per list, and it took 17.4 s on this machine (4 cores, AMD EPYC). That is one sample. I didn't run smaller sizes to confirm the growth rate. Reading the code gives the same answer, and the arithmetic below matches the measured time.

**Cause** (`merge.go`):

1. **Dedup, lines 15–27.** For every incoming event, the code linearly scans all of `out` to look for the same ID. `out` grows toward about 126k unique events. Those come from 200k draws over IDs 0 to 2n−1, so roughly 2n·(1−1/e). Each of the 200k events scans up to 126k entries, averaging about 60k, so that is about 1×10¹⁰ comparisons. This is O(N·U).
2. **Sort, lines 28–36.** This is a selection sort over about 126k elements. Selection sort always does U²/2 ≈ 8×10⁹ comparisons, however the input is ordered. The comparison is a two-field compare, so each one costs more than a plain integer compare. This is O(U²).

Together that is about 2×10¹⁰ simple operations, which is roughly 17 s at about 1 ns each. That fits the measured time.

**Why production takes minutes.** I can't measure production, so this part is a hypothesis. Both passes scale with the square of the input, and production hardware is likely slower per operation than this machine. Contention from other work, or lists with more unique IDs than this benchmark's roughly 63%, would also make it worse. Doubling the input roughly quadruples the time.

**What fixes it** (I haven't tried any of these):
- Replace the linear scan with a `map[uint64]struct{}` seen-set, sized up front. That makes dedup O(N). It must keep first-occurrence-wins, so insert `a` before `b` in order.
- Replace the selection sort with `slices.SortFunc` on (Time, ID). That is O(U log U), about 2M comparisons here versus 8 billion.
- Both changes preserve the output exactly. The (Time, ID) order is total after dedup, so the sort's stability doesn't matter.
- I'd expect the merge to drop from seconds or minutes to tens of milliseconds, but that needs measuring.

**To confirm before changing anything:** run a CPU profile of `BenchmarkMerge`. I expect it to show the dedup loop and the sort's inner loop accounting for nearly all samples, with essentially no allocation cost. A run at 12.5k, 25k and 50k should show time growing about 4× per doubling.
