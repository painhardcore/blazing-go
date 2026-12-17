`Total` now takes about 25 µs per op on BenchmarkTotal, down from about 850 µs. That's roughly 35× faster on a single core, with no allocations instead of 1.35 MB across 66 allocations. The public API and results are unchanged, and the tests, a fuzz run and `go vet` all pass.

| BenchmarkTotal (1 MiB, 33 blocks) | ns/op | throughput | allocations |
|---|---|---|---|
| before | ~850,000 | ~1.2 GB/s | 1.35 MB / 66 |
| after | ~25,000 | ~41 GB/s | 0 B / 0 |

### What changed (`records.go`)
The old `Count` copied each block into a string (`string(block)`), split it into a slice of lines with `strings.Split`, and returned the slice's length. Almost all the time went to copying and allocating.

The record count can be computed directly from the bytes: **number of `\n` bytes, plus 1 if the block is non-empty and doesn't end in `\n`**. That is exactly what the old code returned for every input, including empty blocks, blocks of only `\n`, empty records between newlines, and binary or invalid UTF-8 data. The split only ever cut on the single byte `\n`.

- **Normal blocks:** `bytes.Count(block, []byte{'\n'})`. With a one-byte separator, Go's standard library uses a hand-written vectorized routine on amd64 and arm64. It reads memory without copying or allocating.
- **Very small blocks (under 8 bytes):** a plain loop. Calling the vectorized routine has a fixed startup cost that dominates for a few bytes. On 4-byte blocks the loop is about 25–30% faster (~43k → ~30k ns per 4,096 blocks). I tried cutoffs of 16, 32 and 64, and those made 12–40 byte blocks about 1.5–2.5× slower. Above 8 bytes, timings varied by about 15% between runs on this machine whatever the cutoff, so 8 is a safe choice rather than a precisely tuned one.

`Total` itself is unchanged. It uses the standard library only, and the code builds on any Go version the module supports (`go 1.24` in `go.mod`). I only ran it on Go 1.27.1, not on a 1.24 toolchain.

### How I checked it's correct
I added `count_equiv_test.go`, which keeps the original `strings.Split` version as a reference and compares the new `Count` against it:
- hand-picked edge cases (`""`, `"\n"`, `"\n\n"`, `"\na"`, `\r\n`, NUL and 0xFF bytes);
- 20,000 random binary blocks up to 300 bytes, starting at random offsets;
- a fuzz test (`FuzzCount`), which ran 15 s with no mismatches.

BenchmarkTotal and the existing `TestTotal` are unchanged.

### Why I stopped here
At about 41 GB/s the benchmark runs at roughly memory speed for its 1 MiB of data. Going further would need assembly or `unsafe`, which would mean more risk and less portability for little gain. If tiny blocks turn out to be a big share of real traffic, the 8-byte cutoff is the only setting worth re-measuring on your production CPUs.

The changes are in the working tree and not committed.
