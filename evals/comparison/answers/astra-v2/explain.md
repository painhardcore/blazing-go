`Merge` is slow because **it performs two separate quadratic-time operations, O(n²)**. Doubling the input size roughly quadruples the work.

### Where the time goes

1. **Duplicate detection** — merge.go:17–22 scans every previously accepted event looking for a matching ID. As the output grows, each new event becomes increasingly expensive to check.
2. **Sorting** — merge.go:28–36 implements selection sort. For every output position, it scans all remaining events to find the earliest one. Even already sorted data incurs this cost.

With 100,000 events per collector and no duplicate IDs, that amounts to:

| Operation | Comparisons |
|---|---:|
| Duplicate detection | ~20 billion |
| Sorting | ~20 billion |
| **Total** | **~40 billion** |

Duplicates reduce that count, but both operations remain quadratic when the number of unique IDs grows proportionally with input size.

### What I measured

I ran the unchanged `Merge` function using the existing benchmark's data distribution, with five runs per size.

| Events per collector | Median runtime | Growth |
|---:|---:|---:|
| 2,000 | 5.7 ms | — |
| 4,000 | 27.9 ms | 4.9× |
| 8,000 | 103.9 ms | 3.7× |

The measurements confirm the expected quadratic growth.

Extrapolating from 8,000 to 100,000 events per collector gives approximately **16 seconds on this machine** with the benchmark's duplicate distribution. I didn't run the full production size. Production's longer runtime could reflect fewer duplicates, CPU contention, or hardware differences. A production CPU profile would help establish the exact breakdown.

### What would address it

- Use a Go map to track previously seen IDs, reducing duplicate detection to O(n) on average.
- Use `slices.SortFunc` to sort by time and then ID in O(n log n).

Together, these would reduce the overall complexity from **O(n²) to O(n log n)** while preserving the first-occurrence-wins behavior.

No repository files were modified.