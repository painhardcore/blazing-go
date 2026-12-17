**Cause: `Merge` is quadratic in two separate places, and with about 200k input events each one does roughly 2×10¹⁰ operations.**

**1. Deduplication scans the output for every element** (`merge.go:14-26`)

For each incoming event, the loop walks all of `out` to check whether its ID is already present. `out` grows to about n events, so this costs about n²/2 comparisons. With 200k events that is about 2×10¹⁰ comparisons when most IDs are unique.

**2. The sort is a selection sort** (`merge.go:28-36`)

Each pass scans the rest of the slice to find the minimum, then swaps it into place. That is also n²/2 comparisons, about another 2×10¹⁰, plus up to n swaps. Go's `sort` or `slices` packages would do this in O(n log n).

Together that is roughly 4×10¹⁰ comparisons, which fits "minutes" in production. The inputs are never assumed sorted, so the algorithm does not benefit from the collectors' data being partially ordered.

**What the code is doing correctly:** the sort comparison is a total order on `(Time, ID)`, and IDs are unique after deduplication, so the output is deterministic. The "first occurrence wins" rule holds because `a` is processed before `b`.

**Likely fixes, for when you decide to change it:**
- Deduplicate with a `map[uint64]struct{}` (or a map from ID to index). Checking `a` first and then `b` keeps the first-wins rule and makes this O(n).
- Replace the selection sort with `sort.Slice` or `slices.SortFunc` using the same `(Time, ID)` comparison. This is O(n log n).

`merge_test.go` already has a `BenchmarkMerge`, which would show the before and after numbers.

I did not run the benchmark or change any files. The analysis is from reading the code, so a profile of a real run would confirm the split between the two phases.
