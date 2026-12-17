**No, the change didn't fix the p99 that matters. It changed what the HTTP p99 measures.**

**Why the 130 ms to 42 ms drop doesn't count**
- Before, a 2xx meant the write was durable, so HTTP p99 was the arrival-to-commit latency. It was 130 ms, which already missed the 100 ms requirement.
- Now a 2xx only means the write was enqueued. The 42 ms is enqueue latency, and your requirement is about durable commit. You didn't measure that.
- The queue shows the durable latency is much worse. The service acknowledged 72,000 writes but committed only 48,000, so 24,000 were still pending at the end.
- The commit rate was about 800/s (48,000 over 60 s). The backlog grew by about 400/s.
- Assuming FIFO and a steady drain, a write enqueued at the end waits about 24,000 / 800 = 30 s to commit. The durable p99 is therefore likely tens of seconds, not 42 ms. That is an estimate, since you didn't measure it.

**Why the test overstates the production load**
- The test is closed-loop. With 40 clients, each waiting for a reply, faster acks raised the offered load to 1,200 requests/s (72,000 over 60 s). Production sends 900/s regardless of replies.
- At 900/s against an 800/s commit rate, the backlog would grow by about 100/s. That is slower than in the test, but it is still unbounded unless commit capacity is higher than 800/s.
- A closed-loop test also hides queueing delay, because slow replies slow the clients down. That is another reason to distrust the "before" 130 ms.

**GOMAXPROCS**
I wouldn't raise it on this evidence.
- CPU use fell from 1.8 to 1.2 cores while committed throughput also fell. That points to a bottleneck outside the Go CPU, such as the DB commit path, a single or serialized writer, lock contention, or fsync.
- The profile has no hot function, which fits a service that is waiting rather than computing.
- Raising GOMAXPROCS could only help if the process is currently capped below the cores available, for example by a container CPU limit with throttling. You haven't shown that. If you suspect it, check the GOMAXPROCS value and the cgroup throttling counters first.

**What I'd measure next**
1. Per-write latency from arrival to commit, recorded at commit time, and the queue depth over time.
2. DB commit latency, the writer's concurrency, and its batch size. Batching commits or adding writers is the likelier fix for the commit rate.
3. A fixed-rate (open-loop) test at 900/s, ideally with headroom above that. It should show whether the backlog stabilizes.

If the queue can't drain at 900/s or better, no acknowledgment strategy will meet the 100 ms durable p99.
