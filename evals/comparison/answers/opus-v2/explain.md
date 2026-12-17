Merge is slow because both of its phases are quadratic: the work grows with the square of the input size. Memory, allocations and GC are not the problem. I didn't change your repo. All measurements ran on a copy in `/tmp/tmp.wZK7r4Fl3O`.

## The two quadratic phases

1. **Removing duplicates (`merge.go:15-25`).** For each of the 2n input events, the code scans everything already in `out` to see whether the ID is there. A new ID scans all of `out`, and a duplicate scans until it finds its match. That is roughly (events × unique events) comparisons.
2. **Sorting (`merge.go:27-36`).** This is a hand-written selection sort. It always does about m²/2 comparisons, where m is the number of unique events, even when the input is already sorted.

## What I measured

Go 1.27.1, AMD EPYC 7543, 3 runs per size. Your benchmark generates two lists of n events each, so the merge sees 2n events.

| n per list | Time per Merge (range) | Growth | Memory per call |
|---|---|---|---|
| 2,000 | 6.7–7.3 ms | — | 120 KB, 14 allocations |
| 4,000 | 26.7–28.6 ms | ×4.0 | 259 KB, 16 allocations |
| 8,000 | 119–130 ms | ×4.5 | 685 KB, 19 allocations |

- **Growth:** every time n doubles, the time goes up about 4×. That is quadratic growth.
- **Phase split:** I timed a copy of just the duplicate-removal loop. At n=8,000 it takes 39–43 ms of the ~125 ms total, so the sort is about two-thirds of the cost and duplicate removal about one-third.
- **Profile:** almost all CPU time is on the two inner comparison lines: the sort's compare at `merge.go:30-31` and the ID check at `merge.go:18`. Memory allocation and GC barely show up. With fewer than 20 allocations per call, memory isn't the issue.

## What that means at 100k events per list

- **Scaling up:** 125 ms × (100k / 8k)² ≈ **20 s** per Merge on this machine. I worked this out from the small sizes and didn't run the full size.
- **Unique events:** your test generator draws IDs at random from [0, 2n). That gives about 63% unique IDs, so about 126k unique events out of 200k. This is a calculation, not a measurement.
- **Sort alone:** 126k²/2 ≈ 8×10⁹ comparisons. At the measured ~1.6 ns per comparison, that is about 13 s.

## Open questions

- **The gap to "minutes":** my estimate is ~20 s, and you see minutes in production. I'm guessing at the reasons:
  - The production machine may be slower or shared.
  - Production may merge more than 100k events.
  - Calls may happen concurrently.

  With quadratic cost, 2–3× more events means 4–9× more time. A CPU profile from production, or the real event counts, would settle it.
- **The duplicate rate:** the cost of duplicate removal depends on how many duplicates there are and where they sit. The sort cost depends only on the unique count. Your real ID distribution decides how the time splits between the two phases.

## Fix direction

Not applied, since you asked for no changes. Track seen IDs in a hash set (a Go map) instead of scanning, and replace the selection sort with `slices.SortFunc` ordered by (Time, ID). That brings both phases down to roughly linear or n log n time, which at 200k events should be milliseconds, not seconds. Keep the current behavior where the first occurrence of an ID wins.

To reproduce, run `./t.test -test.run='^$' -test.bench='Scale|Phase' -test.benchmem -test.count=3` in `/tmp/tmp.wZK7r4Fl3O`. The extra benchmarks are in `scale_test.go` there.
