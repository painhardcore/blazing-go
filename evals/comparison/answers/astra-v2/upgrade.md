**Yes. Install Go 1.27.5 for testing.** Both workload sizes show substantial improvements, with lower allocation costs across the board.

| Metric | Single event | Batch of 256 |
|---|---:|---:|
| Decode time | 2.802 → 1.744 µs | 528.5 → 304.8 µs |
| Time saved | 37.78% | 42.32% |
| Speedup | 1.61× | 1.73× |
| Throughput gain | 60.73% | 73.44% |
| Bytes allocated/op | 424 → 136 | 48.12 → 43.85 KiB |
| Allocations/op | 13 → 4 | 1,296 → 522 |

The timing improvements comfortably exceed the reported variability of ±10–13%, with ten samples per version and p<0.001 for both cases.

There is no apparent allocation trade-off. Even with your memory headroom, fewer allocations could help reduce GC pressure, although the benchmarks don't establish that directly.

### Before rollout

I would verify four things.

- **JSON compatibility.** Differential-test both versions against real payloads, malformed JSON, duplicate keys, numeric boundaries, nulls, missing fields, custom unmarshallers and error behavior.
- **Reproducibility.** Repeat interleaved benchmarks on production-equivalent hardware, preserving fresh destination structs and testing both sizes with representative payloads.
- **Service-level performance.** Measure end-to-end throughput, p95/p99 latency, CPU, GC CPU, retained heap and peak memory under realistic concurrency and bursts.
- **Upgrade compatibility.** Run the full test suite, race checks and integration tests, review toolchain compatibility, then canary with a rollback path.

**Decision:** Strong evidence for testing, insufficient evidence for production rollout. The supplied results establish a meaningful decode performance improvement without identifying its underlying cause or guaranteeing equivalent service-wide gains.