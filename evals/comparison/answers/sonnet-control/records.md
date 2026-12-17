I've finished the change and I'm summarizing it now. Nothing is committed.

## What I'd ship

```go
import "bytes"

var lf = []byte{'\n'}

func Count(block []byte) int {
	if len(block) == 0 {
		return 0
	}
	n := bytes.Count(block, lf)
	if block[len(block)-1] != '\n' {
		n++ // final unterminated record
	}
	return n
}
```

`Total` is unchanged. It still sums `Count` over the blocks.

## Why it's faster

The old code made a full copy of every block with `string(block)`. It then allocated a `[]string` of every line with `strings.Split`, only to take `len`. That cost 1.3 MB and 66 allocations per op.

A record count is just the number of `\n` bytes, plus one if the block is non-empty and doesn't end in `\n`. `bytes.Count` with a one-byte separator runs on the standard library's SIMD routine. On amd64 that is AVX2/POPCNT, and other architectures have their own assembly or a generic fallback. It doesn't allocate or look at UTF-8.

## Results

This is the existing `BenchmarkTotal`, run on a 4-core EPYC box in a single-goroutine loop:

| | ns/op | MB/s | allocs |
|---|---|---|---|
| before | 994,651 | 1,054 | 66 |
| after | 30,309 | 34,596 | 0 |

That is about 33× faster with zero allocations.

## Semantics

- **Empty and nil blocks:** they count 0.
- **Empty records:** `"\n\n"` is 2 records.
- **Final unterminated record:** it counts. `"a\nb"` is 2 records.
- **Binary data:** NUL, `0xff`, partial UTF-8 and `\r` are all treated as ordinary bytes. Only `\n` terminates a record.
- **Tiny blocks:** the work is one length check, one call and one last-byte check, with no setup cost.

## Verification

- I added `TestCountMatchesReference` to `records_test.go`. It compares the new `Count` with the original implementation on 20,000 random blocks of 0–199 bytes. The bytes include `\n`, NUL, `0xff` and `0xc3`. It also checks a list of edge cases.
- The existing `TestTotal` passes, `go vet` and `gofmt` are clean, and `BenchmarkTotal` is untouched.
- The package uses only the standard library. The test uses `math/rand/v2`, which exists since Go 1.22, so `go 1.24` in `go.mod` is unaffected.

## Limits

At about 34 GB/s the benchmark is limited by memory bandwidth and per-block call overhead (about 32 KB per block), not by the counting loop. I don't see a safe way to go meaningfully faster in pure Go without assembly, which would hurt portability.

I haven't committed anything. Tell me if you'd like a commit.
