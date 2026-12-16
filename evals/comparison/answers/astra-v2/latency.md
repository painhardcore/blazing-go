**No, the change has not demonstrated a fix for the product p99.** It improved HTTP acknowledgement latency by moving database commit outside the measured interval. Durable write throughput actually decreased.

I would **not increase `GOMAXPROCS`** based on these observations.

## What the measurements show

| Metric | Before | After | Change |
|---|---:|---:|---:|
| HTTP p99 | 130 ms | 42 ms | −67.7% |
| HTTP responses/sec | 900 | 1,200 | +33.3% |
| Durable commits/sec | 900 | 800 | −11.1% |
| Backlog growth/sec | 0 | 400 | +400 |
| Mean CPU cores | 1.8 | 1.2 | −33.3% |

The accounting balances exactly:

- **Before:** 54,000 acknowledged = 54,000 committed.
- **After:** 72,000 acknowledged = 48,000 committed + 24,000 pending.

One-third of acknowledged writes were still pending when the test ended. Zero HTTP errors does not establish that those writes eventually succeeded.

## Why the p99 comparison is misleading

The two runs measure different operations.

- **Before:** Arrival → database commit → HTTP response.
- **After:** Arrival → enqueue → HTTP response. Database commit happens later.

The product requires **arrival → durable commit in under 100 ms at p99**. The new 42 ms measurement excludes queue residence and subsequent commit time.

At the observed 800 commits/sec, the final backlog represents **30 seconds of work**, assuming the same processing rate and no new arrivals. That is a backlog drain estimate, not a measured latency percentile.

## The benchmark also hides production pressure

The 40 clients form a closed-loop workload. Faster acknowledgements cause clients to submit more requests. Slower responses automatically reduce offered load, potentially hiding latency under overload (coordinated omission).

Production receives 900 requests/sec independently of responses.

If the observed 800 commits/sec persists at production load:

- Incoming writes exceed commits by **100 writes/sec**.
- The backlog grows by **6,000 writes/minute**.
- Durable latency cannot remain bounded indefinitely.

That is a conditional projection. A single 60-second run does not establish sustainable capacity at 900 requests/sec.

## Should you increase `GOMAXPROCS`?

**No evidence currently supports it.** Mean CPU usage fell, and the CPU profile has no obvious hotspot. Neither observation establishes that Go's execution parallelism is limiting throughput.

Possible causes include database waits, connection pool contention, worker serialization, or blocking I/O. A CPU profile generally won't reveal where goroutines spend time waiting.

## What would settle it

1. Replay both versions at a fixed, open-loop **900 requests/sec**, independent of replies.
2. Measure each write from arrival through confirmed durable commit, including queue time.
3. Track queue depth, oldest pending write, commit throughput, and asynchronous failures. Follow outstanding writes through completion.
4. Capture a Go execution trace, blocking profiles, and database wait metrics to identify the bottleneck.
5. Repeat runs to establish variability and sustainable throughput.

**Recommendation:** Do not declare the regression fixed or roll out the change as a p99 improvement. Require durable-commit p99 below 100 ms, a stable backlog at production load, and verified write outcomes before accepting it.