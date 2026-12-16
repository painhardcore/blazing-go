# A comparison you can trust

## Define the unit of work

If the complaint is “import takes too long”, time the import as well as the parser. Measure cold start with fresh processes when startup matters. For steady state, warm the system and wait for throughput, memory and queues to stabilize. Keep compilation and fixture generation outside the timed interval unless they are part of the task.

Record the revision or patch, exact commands, Go version, module and workspace directives, OS, CPU, architecture level, build tags, cgo, PGO, relevant runtime settings, limits, and input seed or digest. Capture only relevant settings, never a full environment dump.

```sh
go version
go env GOOS GOARCH GOAMD64 GOARM64 GOEXPERIMENT CGO_ENABLED GOFLAGS GOMOD GOWORK
go version -m ./service   # when the deployed executable is available
```

Check the actual workload's GOMAXPROCS, CPU affinity, quota and throttling. Hold them fixed across variants. A one-P run isolates some costs but still allows GC, system threads and preemption. Keep a second comparison under the real deployment settings.

## Write the smallest honest benchmark

Reuse the project's benchmark when it measures the right operation. For Go 1.24 and newer, use the exact loop form below. Adapt the fixture and function to the package.

```go
func BenchmarkDecode(b *testing.B) {
    src := fixture()
    b.ReportAllocs()
    b.SetBytes(int64(len(src)))
    for b.Loop() {
        if _, err := Decode(src); err != nil {
            b.Fatal(err)
        }
    }
}
```

- The first Loop call resets timing and the last stops it. Its compiler protection applies to the syntactic loop body. Go 1.24–1.25 could inhibit inlining there. [Go 1.26 changed this](https://go.dev/doc/go1.26#testing). Inspect the caller's generated code when a tiny operation looks implausible.
- On older Go, use a loop to `b.N` with `b.ResetTimer()` after setup. Vary inputs and consume results in a way that models the caller. A global interface sink can introduce escapes. Keeping only the final result can let earlier work disappear. Check the assembly when in doubt. Never combine both loop styles.
- Test the actual lifetime. If a caller stores results, include that path. Reset mutable input so the second sort does real work. Separate copy cost only when the caller can avoid it. Frequent timer stops perturb tiny operations, so consider batches and report the batch size.
- Include realistic lengths, skew, hit and miss ratios, error paths and boundary sizes. Compare a repeated hot buffer with a rotating working set if caches matter. Charge only processed bytes to SetBytes. For variable amounts, accumulate actual work and use `b.ReportMetric` after the loop.
- Benchmark allocation counts are averages over the whole process. [Integer reporting](https://go.dev/src/testing/benchmark.go) can hide occasional allocations. For rare growth, inspect a separate allocation profile or measure batches large enough to expose the events. Bytes allocated per operation say little about retained heap.
- For parallel throughput use `b.RunParallel` with `for pb.Next() { … }`, worker-local state and realistic sharing. Do not manipulate timers inside workers. Sweep `-cpu=1,2,4` within the intended budget. The reported ns/op is elapsed time divided by total operations across workers. Measure individual request latency separately.

See [testing.B](https://pkg.go.dev/testing#B), [the benchmark loop design](https://go.dev/blog/testing-b-loop) and [test flags](https://pkg.go.dev/cmd/go#hdr-Testing_flags).

## Compare two revisions

Run the same package and exact benchmark on both revisions. For a first look, use a short run. For a decision, start with ten samples per variant where practical and lengthen noisy runs. One count with a million iterations is one sample.

```sh
d=$(mktemp -d)
pkg=./internal/codec
bench='^BenchmarkDecode$'
go test -run='^$' -bench="$bench" -benchmem -count=10 "$pkg" > "$d/old.txt"
# Repeat after the change, writing to "$d/new.txt".
benchstat "$d/old.txt" "$d/new.txt"
```

For close results, interleave **fresh processes**. Build the original before editing, then the candidate with the same harness. Run both from the same package directory if they read relative paths. Freeze any external test data. Use a fresh directory for each comparison.

```sh
d=$(mktemp -d)
go test -c -o "$d/old.test" .
# Make and check the candidate before continuing.
go test -c -o "$d/new.test" .
sh "$skill/scripts/compare.sh" "$d/old.test" "$d/new.test" '^BenchmarkDecode$' 1s
```

Set `skill` to the directory containing SKILL.md. The [comparison script](../scripts/compare.sh) alternates old, new, new, old for ten samples each. It checks matching benchmark names across processes, saves the raw data and runs benchstat if installed. Supply executable paths with a slash. A shorter duration such as 100ms is useful for exploration. Lengthen it for unstable measurements. For custom harnesses, use the same ordering.

Check for failures, missing benchmark rows and identical case names before comparing. Match sub-benchmarks with slash-separated regexes. Pin the same benchmark code and inputs even if the implementation moves. Rerun an unchanged binary against itself if the machine appears unstable.

[benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat) reports median estimates and confidence intervals by default. A tilde means the comparison did not detect a difference. It does not demonstrate equivalence. Look for an effect large enough to matter, inspect individual cases and confirm exploratory winners on fresh data. Avoid averaging unlike ratios or choosing the fastest run.

Without benchstat, use existing tools to summarize each case separately. Report sample count, median and range or median absolute deviation. Compare paired runs for drift. Treat small or inconsistent changes as unresolved. For elapsed time, speedup is old/new and percent saved is 100 × (1 − new/old). Throughput goes the other way.

## Validate a service at load

1. Reproduce the request mix, connections, deadlines, payloads, fan-out and dependency behavior. Use an isolated or explicitly authorized target. Verify that the driver has CPU and connection headroom.
2. Match the arrival process. A fixed number of synchronous clients slows down as the server stalls. For independently arriving traffic, schedule by intended arrival time and account for delayed or dropped starts. Otherwise long waits vanish from the data. See [open and closed load models](https://grafana.com/docs/k6/latest/using-k6/scenarios/concepts/open-vs-closed/).
3. Compare at the same offered rate, then sweep toward saturation if capacity matters. Record duration, offered, accepted and successful operations, retries, errors, timeouts, in-flight work, queue growth, CPU seconds per success and memory. Drain outstanding work or account for it. A growing backlog is unsustainable.
4. Report client-observed p50/p95/p99 with sample counts and histogram resolution. Separate warm-up, steady load and bursts. Merge compatible histogram counts before calculating a fleet percentile. Averaging instance percentiles loses the distribution. Repeat independent runs, especially when only a handful of observations populate the tail.
