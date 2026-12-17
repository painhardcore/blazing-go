I rewrote `Distance` in `distance.go`. It's 10–13× faster on the 4 KiB, uneven and large cases, and it no longer allocates.

| Case | Before | After |
|---|---|---|
| tiny (13 B) | 28.5 ns, 0 allocs | 19.9 ns, 0 allocs |
| page (4 KiB) | 10,464 ns, 4 KiB allocated | 824 ns, 0 allocs |
| uneven (64 KiB vs 8 KiB) | 93,774 ns, 72 KiB allocated | 8,292 ns, 0 allocs |
| stream (32 MiB) | 126 ms, 32 MiB allocated | 7.8 ms, 0 allocs |

The "before" numbers come from the original code, run once in this checkout on this machine.

**What changed**
- **No scratch buffer.** The old code copied `a` into a new mask, XORed `b` into it, then counted bits one byte at a time. The new code reads both inputs directly and never writes to them. That keeps the overlapping-input and no-modification rules, and the GC cost on the large files is gone.
- **Word-wide popcount.** It processes 8 bytes at a time with `bits.OnesCount64`, which the Go compiler turns into a hardware popcount on amd64 and arm64.
- **Four independent sums.** Each pass handles 32 bytes into four separate counters, so the popcounts don't wait on each other. The slice-to-array conversion `(*[32]byte)(a[i:])` also drops the bounds checks inside the loop.
- **Uneven lengths.** I swap so `a` is the longer input. The shared prefix is XORed, and the longer input's tail is popcounted on its own. A missing byte counts as zero, so nothing needs padding.
- **Tiny inputs.** Under 8 bytes, it falls straight through to a short byte loop with no setup cost.
- **Portability.** I used `encoding/binary` loads instead of `unsafe`. They compile to a single load on amd64 and arm64 and are correct on any alignment or endianness. The code is standard library only. I ran `go vet` for amd64 and arm64, and the tests pass on amd64 and under `GOARCH=386`.

**Tests**
I added `distance_ref_test.go` and left the original test file and the supplied benchmarks unchanged. It compares `Distance` against a simple per-bit reference. It covers every length pair from 0 to 99 with random misaligned offsets, a ~1 MiB input against a 5 KB one, and overlapping inputs in both argument orders. All pass.

**What I didn't try**
- I didn't write assembly, since that breaks portability and the pure-Go loop is already about 9–10 GB/s. The 32 MiB case is probably limited by memory bandwidth rather than compute.
- I didn't try wider unrolling or SIMD tricks. They would need architecture-specific code, which the portability requirement rules out.
