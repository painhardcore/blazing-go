**Yes, install go1.27.5 for testing.** Both sizes got faster by much more than the noise, and memory use went down too. That's enough to justify testing it, but not enough to roll it out. You don't need the memory headroom for this change.

## What the numbers show

| | go1.26.12 | go1.27.5 | Speedup (old/new) | Time saved |
|---|---|---|---|---|
| Decode/one | 2.802 µs ±10% | 1.744 µs ±13% | 1.61× | 38% |
| Decode/batch (256) | 528.5 µs ±10% | 304.8 µs ±11% | 1.73× | 42% |
| Per event in batch | 2.06 µs | 1.19 µs | 1.73× | 42% |

- **The gain is real, but the machine was noisy.** The ranges don't overlap. Decode/one went from about 2.52–3.08 µs to about 1.52–1.97 µs, and the batch went from about 476–581 µs to about 271–338 µs. Even so, a spread of ±10–13% is high for a microbenchmark, which suggests a shared or unpinned machine. It isn't enough to explain a 40% shift.
- **The throughput lines agree with the time lines.** 24.17 MiB/s × 2.802 µs ≈ 71 B per event, and 32.34 MiB/s × 528.5 µs ≈ 17,920 B, which is 256 × 70 B. So the benchmark inputs are tiny events of about 70 bytes.
- **Memory.** Decode/one dropped from 424 B in 13 allocations to 136 B in 4. In the batch, the cost per event went from 192 B in 5.06 allocations to 175 B in 2.04. The batch shed 774 allocations but only about 4.3 KB, roughly 6 B each. So the batch lost many tiny allocations, while the bulk of its bytes (probably the result slice and strings) stayed. The single case also lost about 288 B of fixed per-call overhead.

## What I can't tell from this data

- **What changed.** It could be the `encoding/json` internals, the compiler, or the runtime. If the JSON implementation itself changed, behavior risk is the main concern, not speed.
- **How much the service gains.** Service-wide CPU saved ≈ 0.4 × f, where f is decode's share of service CPU. If decode is 20% of CPU, you'd save about 8%.
- **Whether 70-byte events match production.** Larger, nested or escape-heavy events may gain more or less.

## What I'd verify before rollout

1. **Re-measure fairly.** Build both test binaries once, interleave 10+ fresh processes per binary, and pin them with `taskset`. Use the same `GOAMD64`, `GOEXPERIMENT`, CGO and PGO settings for both. Add a benchmark that uses a real production corpus, with its actual size distribution.
2. **Check that decoding behaves the same.** Decode a production corpus plus fuzzed and adverse inputs with both toolchains and diff the structs and errors. Cover:
   - unknown and duplicate keys
   - case-insensitive field matching
   - invalid UTF-8
   - `null` into non-pointers
   - number overflow
   - `DisallowUnknownFields` and `UseNumber`
   - custom `UnmarshalJSON` methods
   - error types and fields (`*SyntaxError.Offset`, `*UnmarshalTypeError`), and any code that matches error strings

   Read the go1.27 release notes for `encoding/json` and any new GODEBUG settings. The `go` line in `go.mod` sets GODEBUG defaults, so test with the line you'll actually ship.
3. **Run the whole suite** under 1.27.5: all tests with `-race`, `go vet`, and a build of every dependency.
4. **Measure at service level.** Take a CPU profile under production-like load to get f. Then compare end-to-end throughput, p50/p99 latency, GC CPU, live heap and RSS (B/op measures allocation churn, not resident memory), and behavior under `GOMEMLIMIT`. Run your other hot-path benchmarks too, because a runtime change affects more than JSON.
5. **Cover other platforms.** Only linux/amd64 on an EPYC 7543 was measured. Benchmark any arm64 or other CPU targets separately.
6. **Roll out safely.** Canary first, compare its metrics against the current fleet, and keep a tested rollback (the previous binary, or GODEBUG settings to undo specific behavior changes).

If steps 2–4 come back clean and step 4 shows decode is a meaningful share of CPU, roll it out.
