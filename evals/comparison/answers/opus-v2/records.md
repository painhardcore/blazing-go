I'd ship a small rewrite of `Count` and `Total` that counts newlines with `bytes.Count` instead of splitting each block into strings. On your typical input `Total` is about 35× faster, with zero allocations. Both functions keep the same signatures, return the same counts, and don't modify their input.

## Why it was slow

A CPU profile of `BenchmarkTotal` showed the time going to copying each block into a string, building the `[]string` that `strings.Split` returns, and the garbage collection that follows. That was 1.35 MB and 66 allocations per call, all thrown away just to read the slice's length. It's also why the old timings varied so much between runs.

## The change (`records.go`)

```go
func Count(block []byte) int {
	if len(block) == 0 {
		return 0
	}
	n := bytes.Count(block, []byte{'\n'})
	if block[len(block)-1] != '\n' {
		n++ // final unterminated record
	}
	return n
}

func Total(blocks [][]byte) int {
	n := 0
	for _, block := range blocks {
		// Count, inlined by hand: the compiler won't inline it, and the extra
		// call is ~10% of the time when blocks are tiny.
		if len(block) == 0 {
			continue
		}
		n += bytes.Count(block, []byte{'\n'})
		if block[len(block)-1] != '\n' {
			n++
		}
	}
	return n
}
```

The count is the number of LF bytes, plus one if the block doesn't end in LF; empty or nil blocks count as zero. That's exactly what the old split-based code returned. `bytes.Count` with a one-byte separator uses the runtime's SIMD code (AVX2 on this machine), and the `[]byte{'\n'}` literal doesn't allocate.

## Results

Each benchmark ran 10 times per version, alternating between the two, on an AMD EPYC 7543 with Go 1.27.1, compared with benchstat. All differences have p=0.000.

| Case | Before | After | Speedup | allocs/op |
|---|---|---|---|---|
| `BenchmarkTotal` (typical) | 913 µs ±24% | 26.1 µs ±12% | ~35× | 66 → 0 |
| Tiny blocks (0–64 B, uneven) | 8.1 ms ±19% | 505 µs ±11% | ~16× | 63,748 → 0 |
| Binary (random bytes, uneven, unaligned) | 842 µs ±51% | 26.6 µs ±4% | ~32× | 104 → 0 |

The old version's spread is mostly GC noise. Even its fastest runs (~760 µs) were about 29× slower than the new code.

**How close this is to the limit:** a bare `bytes.Count` loop over the same blocks takes 26.0 µs, so the typical case is at that floor (about 40 GB/s). On tiny blocks the floor is about 495 µs, and the new code is within about 2–5% of it.

## Alternatives I measured and rejected

- **Plain `Count` loop in `Total`, no hand-inlining:** equally fast on large blocks, but 11% slower on tiny blocks (588 → 523 µs, p=0.002). That's why I inlined it, at the cost of a few repeated lines.
- **Counting 8 bytes at a time in plain Go for short blocks:** with a 64-byte cutoff it was slower on tiny blocks (~840 µs vs ~600 µs), because random lengths make it mispredict branches while `bytes.Count` already handles short inputs well. With a 16-byte cutoff there was no gain. Not worth the extra code.
- **Package-level `newline` variable vs the inline literal:** no measurable difference, so I chose the literal to avoid adding global state.

## Correctness checks

- **`diff_test.go`** compares the new `Count` against the original code, kept as a test-only reference. It covers about 20,000 random blocks (text, LF-heavy and random binary, at unaligned offsets) and every length from 0 to 70 with an LF at each position. It also checks that the input isn't modified and compares `Total` on the tiny and binary sets.
- **`FuzzCount`** found no differences in about 35 seconds of fuzzing.
- `go vet` passes, the tests also pass as 32-bit x86 (386), and the code passes `go vet` for arm64.

## Things I didn't do or check

- **Not run on Go 1.24 itself.** Everything ran on 1.27.1. The code uses nothing newer than what Go 1.24 already has, and `bytes.Count` exists in all versions.
- **arm64 was only vetted, not benchmarked.** `bytes.Count` is also SIMD-accelerated there.
- **Hand-written assembly or `unsafe`:** I'd expect no gain, since `bytes.Count` already runs at the floor.
- **Profile-guided optimization (PGO):** might inline `Count` automatically and make the hand-inlining unnecessary, but it needs a build change you'd have to approve.

I added two test files, `bench_extra_test.go` (tiny, binary and floor benchmarks) and `diff_test.go`. `BenchmarkTotal` is unchanged, and nothing is committed yet.

To reproduce, run this from the package directory, where `old.test` is built from the original code and `new.test` from this change:
```sh
go test -c -o new.test .
sh <skill-dir>/scripts/compare.sh old.test new.test '^BenchmarkTotal(Tiny|Binary)?$' 200ms
```
