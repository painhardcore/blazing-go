The change lowered HTTP p99 from 130 ms to 42 ms. Whether it fixed the product’s p99 is still unknown. The service now replies after enqueueing, so the 42 ms measures time to acknowledgment and leaves out the wait for a durable commit.

The after run acknowledged 1,200 requests per second and committed 800 writes per second on average. It ended with 24,000 writes pending, one-third of the acknowledged requests. Zero HTTP errors tells us those requests were accepted. The aggregate counts don’t tell us how long individual writes took to commit.

I wouldn’t increase `GOMAXPROCS` based on this evidence. Mean CPU use and the lack of an obvious hot function don’t establish that Go’s parallelism limit is constraining commits. If the measured commit rate of 800 writes per second held under the normal 900 requests per second, the backlog would grow by about 100 writes per second.

To verify the requirement, drive arrivals at 900 requests per second independently of replies and measure each request from arrival through durable commit. Follow writes that are still pending when the run ends so they’re included in the latency measurement.