**Yes, install go1.27.5 for testing.** The benchmark supports testing it but not rolling it out yet.

## What the numbers show

- **Speed:** Both sizes improve by about 38–42%. The ±10–13% noise is high, but the gap is several times larger than the noise, and p=0.000 with n=10.
- **Throughput:** The B/s gains (+61% and +73%) are exactly what the time drop predicts. Both runs also work out to the same input size, about 71 bytes per event (about 17.9 KB per batch). So both toolchains measured the same workload, which makes the comparison more trustworthy.
- **Allocations:** Allocations per op drop on both paths: 13 → 4 for one event, and 1296 → 522 for a batch (about 5 → 2 per event).
- **Bytes allocated:** The single-event path drops 68%. The batch path drops only 9%. The batch path now makes fewer allocations, but they're larger, perhaps buffers or slices sized up front.
- **Memory headroom:** You won't need it, because nothing gets worse. Still, measure memory in the real process rather than relying on B/op.

A change this large across both allocations and speed usually means the decoder implementation changed, not just compiler tuning. That's the main reason to check correctness before rollout.

## What I'd verify before rollout

**1. Decoding behaviour (most important)**
- Run the full test suite with `-race` on 1.27.5.
- Decode a corpus of real production payloads with both toolchains and compare the results. Include messy inputs too:
  - unknown fields and `DisallowUnknownFields`
  - duplicate keys and keys that differ only in case
  - invalid UTF-8
  - `null` into non-pointer fields
  - numeric overflow and `UseNumber`
  - embedded structs and custom `UnmarshalJSON` methods
- Check whether anything depends on `err.Error()` text, such as tests, log parsing, alerts or API responses. Error wording often changes when a decoder is rewritten.
- Read the 1.27 release notes for `encoding/json` and any new GODEBUG settings. Changing the `go` line in `go.mod` also changes the GODEBUG defaults, so decide deliberately whether to change it.

**2. Whether the benchmark holds up**
- Confirm each run really used the toolchain you think. The benchstat header doesn't show the Go version, and `GOTOOLCHAIN` or a `toolchain` line in `go.mod` can switch it silently.
- Re-run with interleaved runs and a higher `-count` on a quieter machine. ±10–13% noise suggests something was interfering, and if the runs were done one after the other, drift could skew the result.
- Check that 71-byte events match production. Benchmark larger events, nested shapes and your real size mix too, because the gain may shrink with larger payloads.

**3. Effect on the whole service**
- Profile under realistic load to see what share of CPU decoding actually takes. A 40% faster decoder only helps as much as decoding matters.
- In a canary, watch p50/p99 latency, CPU, GC frequency and pause times, RSS and heap. The runtime and GC change between versions too, not just the JSON package.

**4. Build and operations**
- Check that CI images, linters, `go vet`, any cgo or cross-compiled targets, and dependencies with version-specific build tags all work.
- Do a staged rollout with a quick rollback path to 1.26.12, and keep the 1.26 build artifact available.

If the decode comparison matches (or every difference is understood and acceptable) and the canary confirms the gain, roll it out.
