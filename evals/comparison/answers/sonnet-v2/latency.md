**No, the change didn't fix p99 against your requirement.** It moved the measurement point. The 42 ms is time to enqueue, not time to durable commit, and these numbers suggest durable latency got much worse.

**What the numbers show**

- **Closed loop.** With 40 clients that wait for each reply, throughput is 40 divided by mean latency. Before, 54,000 / 60 s = 900/s, so mean latency was about 44 ms. After, 72,000 / 60 s = 1,200/s, so mean latency was about 33 ms. The extra 300/s is the clients sending faster because acks come back sooner. It isn't extra capacity.
- **Commit rate fell.** Before, commits were 54,000 / 60 = 900/s. After, they were 48,000 / 60 = 800/s.
- **Backlog.** Writes acked but not committed are 72,000 − 48,000 = 24,000, which matches the pending count at the end. The backlog grew by about 400/s (24,000 / 60 s) and had not leveled off.
- **Projected wait.** If the queue is FIFO and drains at 800/s, the newest write waits about 24,000 / 800 = 30 s to commit. That is roughly 300 times your 100 ms limit. If the backlog grew steadily, the average wait during the run was about 15 s. That is an inference, because queue depth over time wasn't measured.
- **Your real load.** Your normal arrival rate is 900/s, and the test drained only 800/s. Even if drain capacity is a bit higher than this test showed, the queue is at best barely stable and at worst grows about 100/s without bound.

**Caveats**

- The 130 ms "before" p99 already missed the 100 ms requirement.
- Because of the closed loop, that figure also understates what you'd see at a fixed 900/s arrival rate. Slow replies slow the clients, which hides queueing.
- The "after" HTTP p99 can't be compared with it, because the two runs measure different things.
- I don't have durable-commit latency for either run. The 30 s is arithmetic from queue depth and drain rate.

**GOMAXPROCS**

I wouldn't recommend raising it on this evidence.

- CPU use fell from 1.8 to 1.2 cores while the backlog grew. A CPU-starved service would show cores pegged at the limit, and I don't know your GOMAXPROCS or core count.
- A flat CPU profile with a slow drain points to waiting rather than computing. Likely causes are commit or fsync latency, a single writer or too few connections, small batches, or lock waits.
- More Ps only helps if the writer path is CPU-bound and parallelizable. Nothing here shows that.

**What would settle it**

1. Record the time from arrival to commit for each write, then check its p99.
2. Sample queue depth over time to see whether it grows linearly or levels off.
3. Take an execution trace and block/mutex profiles of the writer, and record DB commit latency, batch size and writer concurrency. These show whether it is waiting on I/O, locks or the DB.
4. Rerun open-loop at a fixed 900/s so queueing isn't hidden by the clients waiting on replies.

Raising GOMAXPROCS is worth a test only if the trace shows runnable goroutines waiting for a P. For a real fix, the drain path needs more throughput, for example batched commits or more concurrent writers. The queue also needs bounded depth or backpressure so acks can't run far ahead of durability.
