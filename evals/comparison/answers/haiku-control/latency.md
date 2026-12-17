**No, the change did not fix the p99 you need.** It moved the acknowledgment point, so the 42 ms figure no longer measures what the requirement measures. Raising GOMAXPROCS is also not the right next step.

**Why the 42 ms doesn't count**

- The requirement is p99 from arrival to durable commit. Your HTTP p99 now measures arrival to enqueue. Durable-commit latency was not measured in either run.
- Writes are backing up. Pending writes went from 0 to 24,000 over 60 seconds, so the queue grows by about 400 per second. Committed writes fell from 54,000 to 48,000, about 800 per second. A write that arrives at the end of the run waits behind that backlog. At the drain rate, 24,000 pending writes is roughly 30 seconds of queue. Commit latency is therefore far above 100 ms and rising over the run.
- 24,000 acknowledged writes are not yet durable. If the process crashes now, those writes are lost even though the clients received 2xx responses. That breaks the durability guarantee the service exists to provide.

**Inconsistency in the data**

The workload is 900 requests per second, but the "after" run shows 72,000 2xx responses in 60 seconds, which is 1,200 per second. Either the arrival rate was not 900, the measurement window differs from the stated 60 seconds, or some responses came from warm-up backlog. Check this before drawing conclusions from the throughput numbers.

**On GOMAXPROCS**

I would not raise it. Mean CPU fell from 1.8 to 1.2 cores, the profile shows no hot function, and the backlog is growing while the service is using less CPU, not more. That points to a bottleneck outside Go CPU, most likely the commit path (database, fsync, or the single writer draining the queue). More Ps would add scheduling overhead without increasing commit throughput. The one exception is if the container CPU limit is below the core count Go sees, but nothing you have listed suggests that.

**What I would do**

1. Revert the acknowledge-on-enqueue change, or only ship it with a bounded queue that returns backpressure when full. Otherwise you are trading correctness for a latency number.
2. Measure arrival-to-durable-commit latency per write, and record queue depth over time.
3. Measure database commit latency and batch size. If the drain rate is below 900 writes per second, add group commit or batched writes until it is above the arrival rate.
4. Benchmark with an open-loop load generator at a fixed 900 requests per second. Your closed-loop clients (40 clients, each waiting for a reply) understate latency under load, because a slow service also slows the arrival rate.
