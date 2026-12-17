`Merge` is slow because both of its phases take time proportional to the input size squared. The code runs at most n×(n−1)/2 comparisons in each phase. With 100k events in each list, n is up to 200k, which works out to about 20 billion comparisons per phase.

## 1. Removing duplicates (`merge.go:14-27`)

```go
for _, e := range list {
    for _, o := range out {   // linear scan of everything kept so far
        if o.ID == e.ID { ... }
```

To decide whether an event is a duplicate, the code scans every event it has already kept. The k-th event scans up to k−1 earlier ones, so the scans add up to n²/2.

- Unique IDs are the worst case, because only a match ends a scan early, so a unique ID scans everything.
- In normal operation most IDs are unique, so you get the full cost.
- Duplicates help less than you might expect. Those from `b` are found partway through the scan, and the `b` events that aren't duplicates still scan the whole list.

## 2. Sorting (`merge.go:28-36`)

```go
for i := range out {
    for j := i + 1; j < len(out); j++ { ... find min ... }
    out[i], out[min] = out[min], out[i]
}
```

This is a selection sort. It always runs n²/2 comparisons, even when the input is already sorted, so it never finishes early.

## Measurement

I didn't change your repo. I copied `merge.go` into a scratch directory and timed it on random data, with half of the IDs overlapping between the two lists:

| events per list | time |
|---|---|
| 5,000 | 54 ms |
| 10,000 | 301 ms |
| 20,000 | 824 ms |

Doubling the input made it about 3–5.5× slower, which is roughly squared growth. At 100k per list the input is 5× larger than the last row, so expect about 25× longer: around 20 seconds or more on this machine. In production it can easily reach minutes, depending on CPU, load and how many events are unique.

## How a fix would look (for when you're ready)

- **Duplicates:** keep a `map[uint64]struct{}` of IDs already seen. Each lookup then takes about the same time however many events there are, so the whole phase scales linearly with n.
- **Sorting:** use `slices.SortFunc` (or `sort.Slice`) with the same Time-then-ID order. That takes O(n log n) time, about 3.5 million comparisons instead of 20 billion.
- **Merging instead of sorting:** if each collector already sends its events in time order, you could merge the two sorted lists in a single pass and skip the sort.

Either of the first two changes alone leaves the other phase still squared, so both need to change.

The scratch copy is still in `/tmp/mergebench`. Removing it needs your approval, so you can delete it yourself whenever you like.
