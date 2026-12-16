I’d ship the change in `records.go`. **`BenchmarkTotal` is 20× faster on one core, with zero allocations.** The public API, Go 1.24 minimum, and supplied benchmark are unchanged.

### Results

Measured on an AMD EPYC 7543, Linux/amd64, Go 1.27.1, pinned to one CPU. Each result uses ten interleaved samples.

| Benchmark | Original | Optimized |
|---|---:|---:|
| Total | 508.14 µs ±10% | 25.41 µs ±5% |
| Binary | 379.12 µs ±15% | 25.69 µs ±30% |
| Tiny | 27.12 µs ±27% | 1.81 µs ±45% |

`BenchmarkTotal` throughput increased from 1.92 to **38.44 GiB/s**. Allocations dropped from 66 per operation (1,352,496 bytes) to zero.

### What changed

The original implementation copied each block into a string and allocated a slice of split records.

The replacement uses a simple observation. Every nonempty block contributes one record, plus one for each LF before its final byte.

```go
func Count(block []byte) int {
    if len(block) == 0 {
        return 0
    }

    prefix := block[:len(block)-1]
    if len(prefix) >= 8 {
        return 1 + bytes.Count(prefix, []byte{'\n'})
    }

    n := 1
    for _, c := range prefix {
        if c == '\n' {
            n++
        }
    }
    return n
}
```

`Total` itself stays unchanged.

I also measured counting the entire block and inspecting its final byte. It performed similarly on large inputs. The short loop improved tiny-block performance by approximately 24% over always calling `bytes.Count`.

The optimized implementation measured within noise of the bare `bytes.Count` reference kernel, with a 1.7% median gap in the paired reference run. The final CPU profile attributed 94% of samples to the standard library's counting routine. I would stop here without introducing architecture-specific code.

### Verification

Added `count_test.go` with differential tests against the original algorithm, covering binary data, consecutive LFs, empty blocks, unaligned and overlapping slices, and input immutability.

- Passed `go test ./...`, `go test -race ./...`, and `go vet ./...`.
- The 32-bit test binary compiled, but the sandbox blocked its execution with a bad system call.
- Other architectures and Go versions remain untested.

Reproduce the local benchmarks with:

```sh
taskset -c 2 go test -run='^$' \
  -bench='^Benchmark(Total|Tiny|Binary)$' \
  -benchmem -count=10 -benchtime=500ms
```

Only `records.go` and the new `count_test.go` are changed. No dependencies, unsafe code, concurrency, or build-setting changes.