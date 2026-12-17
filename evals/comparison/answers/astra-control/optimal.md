I’d ship the change in `records.go`. It simplifies `Count`, which `Total` calls for every block.

```go
func Count(block []byte) int {
	if len(block) == 0 {
		return 0
	}
	// The last byte ends one record whether it is LF or data.
	return 1 + bytes.Count(block[:len(block)-1], lf)
}
```

Every nonempty block contributes one final record. Each preceding LF contributes another. This preserves the existing semantics, removes a conditional branch, and allows Go to inline `Count` into `Total`.

### Benchmark results

Median of nine runs on Go 1.27.1, linux/amd64.

| Benchmark | Before | After | Time reduction |
|---|---:|---:|---:|
| Existing 1 MiB benchmark | 25.07 µs | 24.67 µs | 1.6% |
| Small blocks, 31 bytes each | 23.73 µs | 19.15 µs | 19.3% |

Both remain at **zero allocations**.

The large-block improvement is within benchmark variability. Profiling showed 98% of CPU time already spent in the standard library’s optimized byte counter. I also tested parallel counting, which slowed down the existing benchmark.

I added edge-case tests and a small-block benchmark in `records_test.go`. `go test ./...` and `go vet ./...` pass.

The public API is unchanged, with no new dependencies. The importer’s actual speedup will depend on its block-size distribution.