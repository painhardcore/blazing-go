**No, the change did not fix the requirement.** It moved the wait from the HTTP response into a write queue, so the 42 ms p99 no longer measures what the product requires. I also would not raise GOMAXPROCS based on these numbers.

## The p99 numbers measure different things

- **Before:** the response waited for the commit, so 130 ms was the requirement-relevant number. It already failed the 100 ms target.
- **After:** the response returns at enqueue, so 42 ms excludes the commit entirely.

## Queue arithmetic (60 s window)

- Accepted writes: 72,000 / 60 s = 1,200 writes/s.
- Committed writes: 48,000 / 60 s = 800 writes/s.
- Backlog growth: 72,000 − 48,000 = 24,000 writes, or 400 writes/s. This matches the 24,000 pending at the end.
- Before: 54,000 committed / 60 s = 900 writes/s, with no backlog.

If the queue is FIFO and drains at 800/s, a write arriving t seconds into the run waits about (400·t) / 800 = t/2 seconds. That gives roughly 30 s for writes at the end of the run and roughly 15 s for a median write. Durable-commit latency is therefore likely tens of seconds, not under 100 ms. This is an estimate that assumes a steady drain rate; the run does not report the commit latency directly.

## The test is not a like-for-like comparison

- The clients are closed-loop: each waits for a reply. Throughput is therefore set by how fast replies come back, not by the 900 req/s production arrival rate.
- Little's law with 40 clients: 40 / 900 ≈ 44 ms mean before, and 40 / 1,200 ≈ 33 ms mean after. The faster acknowledgment let clients send 33% more load.
- At the production rate of 900 writes/s, a drain of 800 writes/s would still build a backlog of about 100 writes/s, if the drain rate holds.

## CPU and GOMAXPROCS

- CPU fell from 1.8 to 1.2 cores while accepted throughput rose 33% and commit throughput fell 11%. That pattern suggests the service is waiting on the commit path, not saturated on CPU.
- The lack of a hot function fits the same picture.
- GOMAXPROCS adds parallelism for CPU-bound work. It would not raise the commit drain rate, and it is a process-wide setting. You also did not give its current value or the container's core limit.

**Hypothesis, not established:** the commit path, such as database write throughput, connection-pool waits, or fsync, caps drain at about 800 writes/s. The data cannot distinguish these causes.

## Measurements that would settle it

1. Per-write latency from arrival to durable commit, reported as p50 and p99 in the same run. This is the requirement metric, and it is missing.
2. Queue depth over time, to confirm the linear growth and check memory.
3. Maximum sustained commit throughput with a bounded queue at 900 writes/s and above.
4. During the run: database pool wait time, a block profile or execution trace, and the container's CPU quota and GOMAXPROCS.

Candidate directions to test, not verified here: a bounded queue with backpressure, so overload shows up as delayed or rejected requests instead of hidden backlog, or batched commits, which may raise drain above 900 writes/s.
