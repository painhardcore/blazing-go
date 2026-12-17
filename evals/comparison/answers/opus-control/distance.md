`Distance` is now about 2× faster on tiny inputs and 10–18× faster on everything else, with no allocations, and it gives the same answers as the original on every case tested. I haven't committed anything.

Measured on this machine (an AMD EPYC 7543 VM) with your benchmark unchanged, median of 5 runs:

| case | before | after | speedup | allocs |
|---|---|---|---|---|
| tiny (13 + 13 bytes) | 27.0 ns | 13.8 ns | ~2× | 0 → 0 |
| page (4 KiB + 4 KiB) | 9.3 µs | 0.52 µs | ~18× | 1 → 0 |
| uneven (64 KiB + 8 KiB) | 85 µs | 7.5 µs | ~11× | 1 → 0 |
| stream (32 MiB + 32 MiB) | 62 ms | 6.75 ms | ~9× | 1 → 0 |

The VM is noisy, roughly ±10% run to run, so treat the speedups as approximate.

**What changed in `distance.go`:**
1. **No scratch buffer.** The original allocated a buffer as large as the longer input. Now the shorter input is compared against the start of the longer one directly, and the rest of the longer input is just counted.
2. **Large inputs are counted in 64-byte blocks**, using a standard bit-counting trick (Harley-Seal) that needs one hardware popcount per 64 bytes instead of eight. That matters because Go's default x86 build (`GOAMD64=v1`) checks the CPU before every popcount, and a loop doing one per 8 bytes was slowed by those checks.
3. **Short inputs and leftover bytes** are handled 8 bytes at a time. The last 1–7 bytes are read as one overlapping 8-byte load with the already-counted bytes shifted out. Only when the longer input is under 8 bytes does it assemble the bytes by hand.
4. **Portability:** standard library only, no `unsafe` and no assembly. Byte order is fixed explicitly, so big-endian machines give the same results. The counters are `uint64`, so 32-bit platforms can't overflow on very large inputs.

**Why this version:** I measured about a dozen alternatives:
- a popcount per 8 bytes with 4 or 8 running totals (consistently slower);
- 128-byte blocks and a variant with shorter dependency chains (no faster);
- an earlier loop structure that kept more slice bookkeeping live (about 15% slower).

Reading the generated code and timing a reference loop showed that the shipped loop is now limited by how many instructions the CPU can issue, not by memory or by waiting on results. For the tiny case, about 2.5 ns of the 13.8 ns is benchmark and call overhead.

**Tests** (new file `distance_ref_test.go`; `distance_test.go` is untouched):
- Compares against the original code for every pair of lengths from 0 to 200 bytes, plus lengths just around the 256-, 320- and 512-byte block boundaries and 1000. Each pair runs at three misalignments and in both argument orders.
- Checks overlapping inputs and that neither input is modified.
- Checks for zero allocations.
- Includes a fuzz test, which ran about 35 seconds with no failures.

Tests pass on amd64 and 386, and the code vets cleanly for arm64, s390x (big-endian), ppc64 and riscv64. I couldn't run the tests on those last four because there's no emulator here.

**Not done:**
- I built with Go 1.27.1 and didn't test with a Go 1.24 toolchain, since that would mean downloading one. Nothing in the shipped code needs a newer Go than 1.17.
- I didn't benchmark with `GOAMD64=v3` because setting it needed your approval. With that setting, a simpler per-word popcount loop might match or beat this design.
- My experiment file `exp_test.go` is still in the repo because moving it needed approval. It's excluded from normal builds by a build tag (`go test -tags experiments -bench Impls` reruns the comparison), and you can delete it; nothing depends on it.
