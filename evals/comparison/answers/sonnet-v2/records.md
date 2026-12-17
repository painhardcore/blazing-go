I'd ship the `bytes.Count` version with a plain loop for blocks of 16 bytes or fewer. On the typical input `Total` is about 35× faster and no longer allocates. I haven't committed anything.

## What ships

`records.go` now computes a block's record count as its LF count, plus one if the block is non-empty and doesn't end in LF. `Count` and `Total` keep the same signatures. `Count` still returns 0 for nil and empty blocks, still counts empty records, and still doesn't care whether the bytes are UTF-8.

- **Blocks of more than 16 bytes** use `bytes.Count(block, lf)`, which is the standard library's vectorised single-byte count.
- **Blocks of 16 bytes or fewer** use a plain byte loop, because the call overhead of `bytes.Count` dominates at that size.

## Why the original was slow

- **Cause:** it ran `strings.Split(string(block), "\n")` on every block. That copies the block into a string and builds a slice of substrings, only to take `len` of it.
- **Evidence:** the baseline allocated 1.35 MB and 66 times per op on BenchmarkTotal's 1 MiB input. I skipped the pprof profile because the allocation figures made the cause clear.

## Results

Measured with `compare.sh`: 10 interleaved processes per binary, 4 CPUs, AMD EPYC 7543, Go 1.27.1. The original is in the old column.

| Benchmark | Original | `bytes.Count` only | Shipped | Allocations (original → new) |
|---|---|---|---|---|
| BenchmarkTotal (typical, 32 KB blocks) | 888 µs ±19% | 25.1 µs ±5% | about 26 µs ±5% | 66 → 0 |
| Tiny blocks (1–4 bytes, 20k of them) | 1525 µs ±18% | 234 µs ±11% | 133 µs ±12% | 35,000 → 0 |
| Binary (random bytes) | 655 µs ±24% | 25.9 µs ±6% | 25.8 µs ±5% | 66 → 0 |
| Newlines only | 17.6 ms ±8% | 23.8 µs ±4% | 24.2 µs ±13% | 2 → 0 |

- **Typical input:** 888 µs → about 26 µs is roughly 34× faster, about 38 GiB/s. The original's samples were noisy (±19%, 755–958 µs in the 5-run baseline), but the gap is far larger than the noise.
- **Short-block loop:** it cuts the tiny-block case by a further 46%, from 234 µs to 133 µs (p<0.001). On typical input it makes no difference (p=0.63 on a re-run). An earlier +5.8% reading at p=0.02 did not reproduce, so I treated it as noise.
- **Gap to the floor:** `bytes.Count` is the reference kernel, so large blocks are at the floor for this approach. I measured no gap beyond noise.

## Correctness checks

- **Differential test:** `TestCountDifferential` compares `Count` against the original implementation on 20,000 random blocks. The alphabets cover all newlines, `a` and newline, binary bytes including 0x00 and 0xFF, and uniform random bytes. Block starts are unaligned.
- **Exhaustive edge cases:** it also covers lengths 0–70 of all-LF blocks, ending in LF and ending in a non-LF byte.
- **Checks run:** `go vet` and `go test -race` pass.
- **Test file:** `TestTotal` and `BenchmarkTotal` are unchanged. I added the oracle, the differential test and three benchmarks (tiny, binary, newlines-only).

## What I did not try

- **Hand-written assembly or 8-byte SWAR counting:** these would only help if they beat the vectorised `bytes.Count`, and I expect them to lose on large blocks. I didn't measure them.
- **Raising or lowering the 16-byte threshold:** I picked it without sweeping it. The tiny-block case is probably dominated by per-block loop and call overhead, so I'd expect little more to gain.
- **Other platforms and Go versions:** I tested only linux/amd64 on Go 1.27.1. `go.mod` says 1.24, and the code uses no newer APIs. The tests use `math/rand/v2`, which needs Go 1.22 or later. arm64 uses a different `bytes.Count` kernel, so the large-block numbers may differ there.
