# No, the change didn't fix p99, and raising GOMAXPROCS won't help

The 42 ms figure is the time to acknowledge a request. Your requirement is p99 below 100 ms from arrival until durable commit. That number got worse: commits now fall further behind every second.

## What your numbers show

| | Before | After |
|---|---:|---:|
| Responses/s (÷60 s) | 54,000 → **900/s** | 72,000 → **1,200/s** |
| Commits/s | 54,000 → **900/s** | 48,000 → **800/s** |
| Backlog growth | 0/s | 24,000 / 60 s = **400 writes/s** |
| Mean response time (Little's law, 40 closed-loop clients) | 40 / 900 = **44 ms** | 40 / 1,200 = **33 ms** |
| CPU per response | 1.8 cores / 900 = 2.0 ms | 1.2 cores / 1,200 = 1.0 ms |

The counts are consistent: 72,000 acknowledged − 48,000 committed = 24,000 pending.

- **Time to commit in the test:** with 24,000 writes queued and a drain rate of 800/s, the last write acknowledged waits about **30 s** to commit. That is roughly 300 times the 100 ms budget, and it grows the longer the test runs. No percentile of time-to-commit was measured, but with that backlog the p99 is in the seconds, not milliseconds.
- **In production at 900 requests/s:** this load doesn't wait for replies, so arrivals stay at 900/s. Commits ran at 800/s in this test, so the backlog would grow by about 100 writes/s: about 6,000 writes and a 7.5 s delay after one minute, with no upper limit. Before the change, commits matched 900/s with no backlog.
- **Before the change, the requirement was already missed:** the acknowledgment came after the commit, so a 130 ms HTTP p99 means time-to-commit p99 was at least 130 ms. Each client waits for a reply before sending the next request, which hides queueing delay, so under real arrivals at 900/s it was probably higher.
- **Commit throughput fell from 900/s to 800/s.** I can't tell why from these numbers alone (see the measurements below).
- **What a 2xx now promises has changed.** It used to mean the write was durable. Now a crash at the end of this run would lose up to 24,000 writes that clients were told had succeeded. That needs a product decision, not just a performance review.

## GOMAXPROCS: no

- The service used 1.2 cores on average, down from 1.8, while handling more requests. It is waiting, not running out of CPU.
- With no hot function in the CPU profile, the limit is the commit path (database, I/O, the writer), not CPU time.
- More Ps don't raise database commit rate. An extra writer goroutine might, but that is a code change, not a runtime setting.
- One exception to check: whether GOMAXPROCS is below the container's CPU limit, or the container is being throttled by its CPU quota. If either is true, fix that. The data here gives no sign of it.

## Measurements that would settle the cause

1. **Record time-to-commit directly:** stamp each write when it arrives and record latency when it commits. Report that p99, not the HTTP p99.
2. **Use an open-loop load generator** at 900/s, and again at around 1,100/s for headroom, so slow replies can't lower the arrival rate.
3. **On the commit path:** measure database commit latency, writes per transaction and the number of writers. Take an execution trace and a block profile to show where the writer waits.
4. **Explain the drop from 900 to 800 commits/s:** check whether the faster acknowledgment path is now competing with the writer for connections, locks or the database.

## What would likely meet the requirement

- **Batch commits (group commit):** commit many queued writes in one transaction. This is the usual way to push commit throughput well above 900/s.
- **Bound the queue:** when it is full, block the caller or reject the request. By Little's law, 900/s × 0.1 s allows at most about **90 writes in flight**. A deeper queue cannot meet the 100 ms target.
- **Acknowledge after the batch commits** if a 2xx should still mean durable. With batching, the acknowledgment can stay fast and also be truthful.

These are hypotheses until the time-to-commit p99 is measured under open-loop load at 900/s.
