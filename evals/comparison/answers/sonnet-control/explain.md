`Merge` is slow because it has two O(n²) loops, and both run over the full ~200k-event result. I only read the code and didn't run or modify anything.

**1. Linear-scan dedup (lines 14–27).** For every incoming event, the inner loop at line 17 walks all of `out` to look for the same ID.
- With 100k events in each list, `out` grows to about 200k if there are few duplicates.
- That is roughly n²/2 ≈ 2×10¹⁰ ID comparisons.
- Duplicates only end the scan early for events that have one. Unique events scan the whole slice.

**2. Selection sort (lines 28–36).** Lines 28–36 are a hand-written selection sort. It is always O(n²), even if the input is already sorted.
- It makes about 2×10¹⁰ comparisons over 200k elements.
- Each comparison is a multi-field check on a 16-byte struct.

Together that is about 4×10¹⁰ simple operations, which fits "minutes" in production.

**Smaller contributors**
- `out` starts as `nil`, so `append` reallocates and copies repeatedly. This is minor next to the two loops.
- The `[][]Event{a, b}` wrapper is harmless.

**What the code needs**
- **Dedup:** a `map[uint64]struct{}` for seen IDs makes dedup O(n). Keep the a-then-b iteration order so "first occurrence wins" still holds.
- **Sort:** `sort.Slice` or `slices.SortFunc` on `(Time, ID)` is O(n log n). Both are what they should be replaced with.
- **Faster merge, if inputs are already sorted:** if each collector's list is already ordered by Time and ID, a linear two-pointer merge removes the sort entirely. Check that assumption first, because the current code doesn't rely on it.
- **Allocation:** preallocate `out` with `make([]Event, 0, len(a)+len(b))`.

Expect the 200k-event case to drop from minutes to well under a second.

**Check before changing**
- `merge_test.go` has a `BenchmarkMerge`. Run it at a few sizes, such as 1k, 10k and 100k, to confirm the quadratic growth: doubling n should roughly quadruple the time.
- A `pprof` CPU profile will show the time split between the dedup loop and the sort loop. I expect it roughly even.

I can profile or benchmark it, or make the fix, if you'd like.
