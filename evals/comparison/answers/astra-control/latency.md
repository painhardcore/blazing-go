**The change improved HTTP p99, but it did not demonstrate that the product’s p99 requirement is met.** There is also evidence that write throughput has regressed.

### What the measurements show

| Metric | Before | After |
|---|---:|---:|
| HTTP responses/sec | 900 | 1,200 |
| HTTP p99 | 130 ms | 42 ms |
| Durable commits/sec | 900 | 800 |
| Backlog growth/sec | 0 | 400 |
| Mean CPU usage | 1.8 cores | 1.2 cores |

The HTTP p99 improved by 68%, while durable write throughput fell by 11%.

### Why the apparent improvement is misleading

**1. The latency measurement changed meaning.**  
Previously, HTTP latency included the database commit. Now it ends when the write is enqueued. The 42 ms p99 excludes queueing and commit time, both of which count toward the product requirement.

**2. The service is accumulating unfinished work.**  
After the change, 72,000 requests succeeded, but only 48,000 writes committed. The remaining 24,000 were pending at the end of the run. Zero HTTP errors therefore does not establish successful durable completion.

At the observed commit rate of 800 writes/sec, even the normal production arrival rate of 900 requests/sec would grow the backlog by 100 writes/sec **if that commit rate persists**. That is 6,000 additional pending writes per minute.

**3. The benchmark does not reproduce production traffic.**  
The 40 clients form a closed-loop workload. Faster acknowledgements cause them to submit more requests, so the two runs offered different loads. Production arrivals are independent of responses. This benchmark can therefore obscure latency problems and does not provide a controlled comparison at 900 requests/sec.

### Should you increase `GOMAXPROCS`?

**No, I would not recommend it based on these observations.**

Mean CPU usage actually decreased, and there is no evidence here that CPU scheduling capacity is limiting commit throughput. The absence of a hot function in a CPU profile also tells us little about time spent waiting on database operations, connection pools, locks, or other blocking resources.

### What I would measure next

- Run both versions with an independent, fixed arrival rate of 900 requests/sec.
- Measure each write from arrival through confirmed durable commit, including queueing time.
- Track queue depth, queue age, commit throughput, and eventual write failures.
- Account for every submitted write, including those still pending when traffic stops.
- Investigate database latency, connection-pool waits, worker concurrency, and blocking before tuning `GOMAXPROCS`.

**Verdict:** The HTTP endpoint acknowledges requests faster, but the actual durable-commit p99 remains unknown. The growing backlog is a serious warning sign. I would not sign off on the 100 ms requirement from these results.