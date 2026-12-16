Yes. Install Go 1.27.5 for testing. Both decode sizes show substantial gains, and both allocate fewer bytes per operation. The results are strong enough to justify testing and cover only the supplied Linux/amd64 benchmark.

| Workload | Time per operation | Throughput | Bytes allocated per operation | Allocations per operation |
|---|---:|---:|---:|---:|
| Single event | 2.802 → 1.744 µs (−37.78%) | +60.73% | 424 → 136 B (−67.92%) | 13 → 4 |
| Batch of 256 | 528.5 → 304.8 µs (−42.32%) | +73.44% | 48.12 → 43.85 KiB (−8.86%) | 1,296 → 522 |

Each result has 10 samples per toolchain. The reported timing spread is ±10–13%. For batches, the allocation count dropped sharply while allocated bytes fell by about 9%, so I’d pay particular attention to memory under sustained batch load.

Before rollout, I’d verify three things:

- **Decode compatibility.** Compare decoded values and error handling across versions with representative production payloads for both sizes. Include missing and `null` fields, numeric boundaries, malformed JSON, and the destination state after a batch decode fails.
- **Service performance and memory.** Compare CPU, throughput, and p95/p99 latency at the same offered load, then test near peak load with the production mix of single events and batches. Check allocation rate, GC CPU, live heap, and peak RSS. A faster service can allocate more bytes per second at saturation even when bytes per operation fall.
- **Deployment compatibility.** Run the full test suite and build the production artifact for each deployed target. Canary the new build against the current one and check error rates, tail latency, and memory against rollout thresholds. Keep the current build available for rollback.