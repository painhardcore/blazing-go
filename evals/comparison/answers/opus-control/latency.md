# Did the change fix p99? No.

The 130 ms → 42 ms improvement measures a different thing. HTTP p99 used to cover arrival until durable commit. Now it only covers arrival until enqueue. The requirement is arrival until durable commit, and on that measure the new version is much worse.

## What the numbers show

**The commit pipeline can't keep up with production traffic.**
- After the change, commits ran at 48,000 / 60 s = **800 writes/s**.
- Production sends **900 requests/s** regardless of replies.
- So in production the queue would grow by about 100 writes/s with no limit. Commit latency would keep rising for as long as the load lasts. No p99 target can be met that way.

**The test already shows the backlog.**
- 72,000 writes were acknowledged, 48,000 committed, and 24,000 were pending at the end (72,000 − 48,000 = 24,000).
- The queue grew by about 400 writes/s during the run (1,200 accepted/s against 800 committed/s).
- At 800/s, the last write acknowledged would wait about **30 seconds** for its commit. Arrival-to-commit p99 is in the tens of seconds, not 42 ms.

**Commit throughput may have dropped.** Before, 900 writes/s were committed. That figure was capped by the test's 40 clients, so the real capacity was at least 900/s. After, it's 800/s. The new enqueue-and-write path seems to commit more slowly than the old one.

**The load test doesn't match production.** With 40 clients that each wait for a reply, request rate is 40 ÷ latency. Faster acknowledgements therefore produced more requests (1,200/s instead of 900/s), which filled the queue faster. Production arrivals are independent of replies, so this test can't predict production latency. It also never shows queueing delay, because clients stop sending while they wait.

**Acknowledged writes are no longer durable.** At the end of the run, 24,000 writes had been acknowledged but not committed. If the process crashed then, those writes would be lost even though clients got a success response. That's a change to the API's contract, separate from the latency question.

**The old version didn't meet the target either.** Its p99 was 130 ms, above 100 ms, and it was measured with the same test that doesn't match production.

## Should you increase GOMAXPROCS?

I wouldn't. Nothing here points to a CPU limit:
- Mean CPU fell from 1.8 to 1.2 cores while the backlog grew. The writer is waiting on something, not running out of CPU.
- Since mean CPU was above 1 core, GOMAXPROCS is already at least 2. The service used less CPU than it had in the earlier run.
- A CPU profile with no hot function also fits work that is mostly waiting. Likely candidates are database commit time, a single writer goroutine, small or missing batches, connection-pool limits, or lock contention.

## What I'd do next
1. **Measure the right latency.** Record a timestamp when each request arrives and again at its durable commit. Report p99 of that, plus queue depth over time.
2. **Use a load generator that matches production.** Send requests at a fixed rate (900/s, then above it) without waiting for replies, and record latency from each request's scheduled send time.
3. **Find the writer bottleneck.** Look at blocking and mutex profiles, an execution trace, database commit latency, and connection-pool wait time. Check whether writes are batched. Grouping many writes into one transaction is usually the biggest win when per-commit cost is the limit.
4. **Decide what an acknowledgement should mean.** Either acknowledge after commit again, or get explicit sign-off that acknowledged writes can be lost. In either case, put a size limit on the queue and add backpressure so it can't grow forever.

The change made the HTTP metric look better while making arrival-to-commit latency and durability worse. The bottleneck is commit throughput, and GOMAXPROCS won't change that.
