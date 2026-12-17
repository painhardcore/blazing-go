`Merge` is slow because **it performs two separate quadratic O(n²) operations**. At 100k events per collector, that means billions of comparisons.

I ran the existing benchmark with CPU profiling. A single merge took **17.26 seconds** on this machine.

| Bottleneck | CPU time | Share |
|---|---:|---:|
| Duplicate detection | 5.9s | 34% |
| Sorting | 11.1s | 65% |
| Everything else | ~0.2s | 1% |

### 1. Duplicate detection — merge.go:17–22

For every incoming event, the function scans the accumulated output to check whether its ID already exists.

```go
for _, o := range out {
    if o.ID == e.ID {
        dup = true
        break
    }
}
```

As the output grows, each lookup becomes more expensive. With 200k distinct events, this requires nearly **20 billion ID comparisons**.

### 2. Sorting — merge.go:28–36

The function implements selection sort. For each output position, it searches the entire remaining slice for the smallest event by time and ID.

With 200k distinct events, that's another **20 billion comparisons**, even if the events are already sorted.

### Why this becomes so expensive in production

Quadratic algorithms scale poorly. Assuming a similar proportion of unique IDs, doubling the input size roughly quadruples the work.

| Events per collector | Relative work |
|---:|---:|
| 1,000 | 1× |
| 10,000 | 100× |
| 100,000 | 10,000× |

The production timing will depend on hardware, CPU limits, and duplicate frequency. The profile confirms that these two loops account for essentially all CPU time.

### What would eventually fix it

- Use a hash map for duplicate detection, reducing it to expected **O(n)**.
- Use Go's standard sorting implementation, reducing sorting to **O(n log n)**.

Both changes could preserve the existing first-occurrence-wins behavior and ordering rules.

**No code was modified.** The working tree remains clean.