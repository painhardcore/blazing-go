`Merge` is slow because it does two quadratic scans when most event IDs are distinct. With 100,000 events per collector and no duplicate IDs, those scans perform about **40 billion comparison iterations** in a single call.

- **Deduplication scans the output for every input event.** To keep the first occurrence of each ID, `Merge` walks the events it has already accepted. A new ID makes it scan the entire output so far. With 200,000 distinct IDs, that’s about 20 billion ID checks. merge.go
- **Selection sort scans the remaining output for every position.** It searches the entire unsorted tail for the next event by time, then ID. With 200,000 retained events, that’s another 20 billion iterations, even if the events arrive in sorted order. merge.go

The existing benchmark took **17.8 seconds for one merge** locally with 100,000 generated events per collector. The generator produces repeated IDs, so the benchmark has fewer retained events than the all-distinct case. The exact production timing remains unverified. merge_test.go

No code was changed.