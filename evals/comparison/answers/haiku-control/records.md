`Total` is now about 37× faster on the benchmark on this single core: 950 µs → 26 µs per op (≈1.1 GB/s → ≈40 GB/s), and 1.35 MB / 66 allocs → 0 allocs. I haven't committed anything.

**What I'd ship**

The old code copied every block into a string, split it into a slice of substrings, and then used only the count. The count is just the number of LF bytes, plus one if a non-empty block doesn't end in LF. `records.go` now does exactly that with `bytes.Count(block, []byte{'\n'})`. That's a standard-library routine that scans many bytes per instruction on amd64 and doesn't depend on the content, so binary data costs the same as text.

```go
var lf = []byte{'\n'}

func Count(block []byte) int {
	if len(block) == 0 {
		return 0
	}
	n := bytes.Count(block, lf)
	if block[len(block)-1] != '\n' {
		n++
	}
	return n
}

func Total(blocks [][]byte) int {
	n := 0
	for _, block := range blocks {
		if len(block) == 0 {
			continue
		}
		n += bytes.Count(block, lf)
		if block[len(block)-1] != '\n' {
			n++
		}
	}
	return n
}
```

`Total` inlines the logic instead of calling `Count`. That's a small choice for a hot loop; calling `Count` would be equally correct.

**Why the semantics are unchanged**

- Empty block → 0.
- `"\n"` → 1, `"a\n\n"` → 2, `"a\nb"` → 2, `"one"` → 1. These match the old split-based results.
- Bytes don't need to be UTF-8, and NUL and 0xFF bytes count like any other byte.

**Checks I ran** (Go 1.27.1, go.mod still says 1.24, standard library only)

- `go test`, `go vet`, and `gofmt -l` are clean.
- I added `records_equiv_test.go`. It keeps the original algorithm as a reference and compares `Count` and `Total` against it on hand-picked cases, plus a `FuzzTotal` target. A 20-second fuzz run produced no mismatches.
- `BenchmarkTotal` is untouched in `records_test.go`.

**Not covered**

- The benchmark uses 32 KB blocks of ASCII log lines. I didn't benchmark tiny blocks separately. Their cost is one short function call per block, which I'd expect to be negligible, but I haven't measured it.
- I didn't try a hand-written SWAR loop. The standard library's counter is already vectorized, so I don't expect a hand-written version to beat it by much, and it would be more code to maintain.

**Files changed (not committed)**

- `records.go` (modified)
- `records_equiv_test.go` (new)
