`Merge` does two expensive things, both quadratic in the number of events:

- **Duplicate detection:** for each incoming event, it scans all events already in `out` to see whether the ID has appeared. With 100,000 events in each list and few duplicates, this can mean on the order of **20 billion ID comparisons**.
- **Sorting:** it then uses selection sort, comparing each event with the remaining events. For roughly 200,000 unique events, that’s about **20 billion time/ID comparisons**.

Together, that’s around **40 billion comparisons** in the low-duplicate case, which explains why production merges can take minutes. The benchmark’s generated lists also contain many duplicate IDs, but duplicate checks still scan `out` repeatedly.

I only inspected the code; I made no changes.