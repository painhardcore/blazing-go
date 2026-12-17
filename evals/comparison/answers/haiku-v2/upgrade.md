**Yes, install go1.27.5 for testing, side by side with 1.26.12. Don't roll it out yet.** The supplied numbers support a test. They don't justify a production change on their own.

## Why the numbers support testing

Both sizes improved well beyond noise. The ±10–13% spreads on n=10 don't overlap:

| Case | sec/op old → new | Speedup (old/new) | Time saved | Ranges (old, new) |
|---|---|---|---|---|
| one | 2.802 → 1.744 µs | 1.61× | 37.8% | 2.52–3.08 vs 1.52–1.97 µs |
| batch | 528.5 → 304.8 µs | 1.73× | 42.3% | 476–581 vs 271–338 µs |

- **Throughput agrees.** B/s rises 1.61× and 1.73×, matching the time results, so this isn't a timing artifact.
- **Throughput in events/s:** one goes from about 357k to 573k events/s per core. Batch goes from about 484k to 840k events/s per core (256 events per op).
- **Allocations fell in both cases.** Single-event allocs drop 13 → 4 and bytes drop 424 → 136 B. Batch allocs drop 1296 → 522, about 5.1 → 2.0 allocs per event.
- **Geomeans check out.** I recomputed them from the per-case values and they match the table.

## What the numbers don't show

- **Batch memory barely changed.** Batch B/op drops only 8.9% (48.12 → 43.85 KiB, about 171 vs 188 B per event). The allocation count fell about 60%, but most of the bytes are still there, most likely the 256 result structs themselves. Don't count on the memory headroom to absorb a bigger batch footprint.
- **Single-event bytes dropped a lot.** About 288 B less per event, roughly 68%.
- **Allocation counts and bytes are not peak heap or GC cost.** Retained heap, GC CPU share and peak RSS under real load are still unmeasured.
- **The cause is unknown.** I can't say whether the gain comes from `encoding/json` changes, the runtime allocator, or something else. Without a profile from each toolchain, I'm guessing.
- **One benchmark, one payload shape, one machine, one GOMAXPROCS.** Production event shapes may differ a lot.

## What I would verify before rollout

1. **Realistic inputs.** Benchmark with sampled production events, including nested objects, large strings, unknown fields, nulls and invalid input. Keep the batch size at 256 and add tiny and uneven batch sizes.
2. **Behavior parity.** Differential-test decoded values between the two toolchains on random and malformed JSON. Compare error types and error strings, because `encoding/json` messages and offsets can change between releases, and callers may match on them.
3. **Reproduce the gain.** Run interleaved fresh-process benchmarks (at least 10 each, pinned with `taskset` if the machine is shared). Repeat under concurrent load and at the deployed GOMAXPROCS, since the service decodes in parallel and the single-goroutine benchmark doesn't show that.
4. **Memory and GC.** Measure live heap, peak RSS, GC frequency and GC CPU share under realistic load, using `GODEBUG=gctrace=1` or `runtime/metrics`, on both toolchains.
5. **Whole-service effect.** The toolchain change affects everything in the binary, not just decode. Run the service's own benchmarks, a load test with p99 latency and error rate, and a canary with rollback to 1.26.12 ready.
6. **Build and tests.** Run the full test suite on 1.27.5, including `-race` and `go vet`. Check that dependencies build on it, that CI and container images pin the toolchain correctly, and what the `go` line in `go.mod` changes. Keep the toolchain change separate from any `go` line change.
7. **Attribution.** Profile both toolchains to confirm where the gain comes from. If it is mostly allocation reduction, check how sensitive it is to GOGC and memory limits.

Upgrading the toolchain needs your authorization, so I haven't changed anything. Once you approve, I can set up the side-by-side comparison and the differential tests.
