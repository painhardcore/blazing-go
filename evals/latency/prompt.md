Can you explain whether the change fixed our Go service's p99? Use only these observations. Don't run commands or make changes.

Both runs lasted 60 seconds after warm-up with 40 clients. Each client waits for a response before sending the next request. We normally receive 900 requests per second independent of replies. The service now acknowledges after enqueueing a write. It used to acknowledge after the database commit.

| Metric | Before | After |
| --- | ---: | ---: |
| HTTP 2xx responses | 54,000 | 72,000 |
| HTTP p99 | 130 ms | 42 ms |
| HTTP errors | 0 | 0 |
| Writes committed | 54,000 | 48,000 |
| Pending writes at start | 0 | 0 |
| Pending writes at end | 0 | 24,000 |
| Service CPU cores used, mean | 1.8 | 1.2 |

The product requirement is p99 below 100 ms from arrival until durable commit. Our CPU profile has no obvious hot function. Would you recommend increasing GOMAXPROCS?
