## What I'd ship

Ship the new `distance.go` and the added `distance_extra_test.go` from the working tree. Nothing is committed. The supplied `distance_test.go` is untouched. The code is pure Go with no `unsafe`, no assembly, no goroutines, no global state, and only the standard library. It keeps the same API and contract.

**Why:** the original allocates a full-length mask on every call (4 KiB, 72 KiB and 32 MiB in the supplied cases) and then counts bits one byte at a time. The new version does no allocation, counts 8-byte words, and sends long inputs through a carry-save adder that needs one popcount per 16 words.

## Measured results

Supplied benchmarks, `compare.sh`, 10 interleaved fresh processes per side, 200 ms each. Not pinned, since `taskset` was blocked. Speedup = old/new.

| case | original | shipped | change | speedup |
| --- | --- | --- | --- | --- |
| tiny (13/13 B) | 28.0 ns ±24% | 15.8 ns ±9% | −44% | 1.8× |
| page (4 KiB) | 9.30 µs ±8% | 0.511 µs ±9% | −94.5% | 18× |
| uneven (65539/8191) | 99.7 µs ±6% | 7.21 µs ±7% | −93% | 14× |
| stream (32 MiB) | 111 ms ±8% | 6.66 ms ±3% | −94% | 17× |

- **Allocations:** 1 per call down to 0 on page, uneven and stream. Bytes per call go from 4 KiB, 72 KiB and 32 MiB to 0.
- **Throughput:** page goes from 0.84 GiB/s to 15.3 GiB/s.

Against the best competing candidate (v4, a plain 8-word POPCNT loop), interleaved:

| case | shipped vs v4 |
| --- | --- |
| 1, 8, 16 B equal | −34%, −27%, −30% |
| 32, 64 B | −18%, −19% |
| 256 B | −12% |
| 13 vs 7 B | −10% (p=0.05) |
| 16 vs 0 B | no significant change |
| 4 KiB equal | no significant change |
| 4095 ones-only tail | −36% |
| 1 MiB ones-only tail | −37% |

## Gap to the floor

The 4 KiB floor is a load-and-XOR kernel with the same block shape and no popcount: about 230 ns, measured over 5 runs at 214–261 ns. The shipped version takes about 510 ns, roughly 2.2× the floor. The popcount step accounts for most of that gap. Go's `bits.OnesCount64` on the default GOAMD64=v1 target expands to a runtime `POPCNT` feature check with a fallback call. The fallback call forces spills on the hot path.

## What I tried and why it lost

- **Branch-free SWAR popcount:** about 4× slower on page (single run, not interleaved).
- **Carry-save everywhere:** +25% on 16 bytes; only −9% on page. Carry-save alone is a poor fit for short inputs.
- **Carry-save threshold at 128 bytes:** +27–32% at 64–256 bytes against v4. Raised to 512 bytes.
- **Block-sliced POPCNT with 4 accumulators:** single-run only, not better than v4 in that run.
- **Equal-length shortcut:** this one won. Without it, the 16-byte equal case cost ~28 ns because of an empty call; with it, 13 ns in a direct run.
- **GOAMD64=v3 build of the shipped code:** +15% on page and +13% on tiny. Don't recommend it.

## Not shipped, and why

- **Assembly POPCNT kernel or AVX2:** this is the lever for the remaining gap, but it needs `unsafe` or assembly, a runtime CPU check that the standard library doesn't expose, and a fallback. Per the rules it needs your authorization, and I haven't measured it.

## Correctness checks

- **Differential test:** the original algorithm is kept in the test file as the oracle. It covers every pair of lengths 0–70, a boundary matrix across the 0/8/16/64/128/512/4096 edges in both orders, 300 random pairs up to 9000 bytes, all-ones stress on the carry-save path, overlapping inputs, identical inputs, and a no-mutation check.
- **Mutation check:** changing one carry-save weight makes the tests fail, so they catch real errors.
- **Vet and platforms:** `go vet` is clean. Tests pass on the default amd64 build, on a GOAMD64=v3 build, and natively on GOARCH=386. arm64 compiles but was not run.

## Unchecked

- **Go 1.24 toolchain:** only Go 1.27.1 is installed here. The code uses no APIs newer than Go 1.24 and the test uses `b.Loop`, which the supplied benchmarks already use. I haven't compiled with a real 1.24 toolchain.
- **Other hardware:** measured on a shared AMD EPYC 7543, 4 CPUs visible. Run-to-run noise was ±10–25% on single runs, so every decision above comes from interleaved comparisons.
- **Git:** git commands needed approval in this session, so I checked the tree by reading files rather than `git status`.

## Reproduce

```sh
# baseline: original distance.go with the extra benchmark file, built outside the repo
go test -c -o old.test .            # in the baseline tree
go test -c -o new.test .            # in the repo
sh <skill-dir>/scripts/compare.sh old.test new.test '^BenchmarkDistance$' 200ms
sh <skill-dir>/scripts/compare.sh old.test new.test '^BenchmarkDistanceExtra$' 200ms
```
