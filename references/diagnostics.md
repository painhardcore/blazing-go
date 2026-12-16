# Find the cost that matters

Pick one question per capture. [Go diagnostics](https://go.dev/doc/diagnostics) describes how profilers interfere. Keep the matching executable and source revision. Prefer the actual process when the benchmark omits the problem.

| Observation | First evidence | What could mislead you |
| --- | --- | --- |
| CPU seconds per operation rose | CPU profile, then annotated hot caller | Waiting is largely invisible |
| GC CPU or allocations rose | alloc_space and alloc_objects, bytes per success | Churn can coexist with a flat live heap |
| Memory grows after bursts | Comparable post-GC inuse_space profiles, runtime memory and RSS | An allocation stack cannot identify the retaining reference |
| Requests stall at low CPU | Execution trace and dependency timings | Summed goroutine waits can dwarf elapsed time |
| Scaling flattens with more workers | Block and mutex profiles, quota and scheduler delay | The unlock site often owns the critical section |
| Rare stalls or goroutine growth | Trace around the event, repeated goroutine stacks | A single snapshot includes healthy idle workers |

## Capture locally

From the package directory, build once. Run only the command for the required profile. Adjust duration to get enough samples in the suspect path. Test setup, GC and background work may appear in profiles even when benchmark timing excludes them.

```sh
d=$(mktemp -d)
go test -c -o "$d/pkg.test" .
capture_benchmark() {
  "$d/pkg.test" -test.run='^$' -test.bench='^BenchmarkDecode$' \
    -test.benchtime=3s "$@"
}
capture_benchmark -test.cpuprofile="$d/cpu"
go tool pprof -top "$d/pkg.test" "$d/cpu"
go tool pprof -top -cum "$d/pkg.test" "$d/cpu"
go tool pprof -list='Decode' "$d/pkg.test" "$d/cpu"

capture_benchmark -test.memprofile="$d/heap"
go tool pprof -top -alloc_space "$d/pkg.test" "$d/heap"
go tool pprof -top -alloc_objects "$d/pkg.test" "$d/heap"
go tool pprof -top -inuse_space "$d/pkg.test" "$d/heap"

capture_benchmark -test.blockprofile="$d/block" -test.blockprofilerate=1
capture_benchmark -test.mutexprofile="$d/mutex" -test.mutexprofilefraction=1
go tool pprof -top "$d/pkg.test" "$d/block"
go tool pprof -top "$d/pkg.test" "$d/mutex"

capture_benchmark -test.trace="$d/trace"
go tool trace -pprof=sched "$d/trace" > "$d/sched.pprof"
go tool pprof -top "$d/pkg.test" "$d/sched.pprof"
```

Sampling every event can be expensive. Use those settings for short local investigations. A short benchmark's final heap can be nearly empty because its local structures are already dead. Measure retention while the owner is alive.

## Interpret the evidence

**CPU.** Flat samples land in the function itself. Cumulative samples include descendants. Follow a costly runtime leaf such as mallocgc or memmove up to the application caller responsible for the volume. Do not add overlapping cumulative percentages. Inspect absolute CPU per unit of work. A rising share can accompany falling cost. Equal-duration captures may cover different operation counts. Compare fixed work or normalize by completions. [Reading pprof](https://go.dev/blog/pprof)

**Heap.** The [runtime profiler](https://pkg.go.dev/runtime/pprof#Profile) samples allocations. The heap view normally reflects the last completed collection. Use `-inuse_objects` for populations of small live objects. Compare snapshots at the same workload phase using `go tool pprof -top -inuse_space -base=early.pb.gz late.pb.gz`. Inspect what owns the surviving objects. A tiny slice can retain a large array. Use `-test.memprofilerate=1` only for a separate, bounded attribution run when ordinary sampling misses a site.

**Synchronization.** Block profiles show where goroutines waited on synchronization. Mutex profiles attribute contention to the end of the critical section, often Unlock. Five waiters blocked for one second can contribute five seconds of delay. Inspect work done while holding the lock and which keys or callers contend. Confirm with a representative parallel workload.

**Timeline.** Open `go tool trace "$d/trace"` locally for individual stalls. Follow a slow request from creation to completion. Separate runnable time from running, synchronization, syscalls and network waits. Replace `sched` above with `sync`, `syscall` or `net` for aggregate delay. A trace of the Go process cannot explain what a remote server did. Correlate request IDs and downstream spans. See [trace commands](https://pkg.go.dev/cmd/trace).

## Investigate a running service

- Use existing private, authorized [pprof endpoints](https://pkg.go.dev/net/http/pprof) or the service's capture system. Never expose a debug listener publicly. Bound the time and storage. CPU uses `/debug/pprof/profile?seconds=30`. For supported profiles, `seconds=N` requests a delta. A heap delta measures change in the selected sample type. Forced GC perturbs the service. Block and mutex data require sampling to be enabled.
- Add low-cardinality [pprof labels](https://pkg.go.dev/runtime/pprof#Do) for CPU and goroutine attribution when authorized. Use [trace tasks and regions](https://pkg.go.dev/runtime/trace) across goroutines for a logical operation. For intermittent incidents on Go 1.25+, consider a bounded [flight recorder](https://go.dev/blog/flight-recorder) with a rate-limited trigger. Its window settings do not guarantee a hard memory cap. Measure overhead before leaving it on.
- For growing goroutine counts, compare stacks before and after the triggering workload drains. [Go 1.27](https://go.dev/doc/go1.27) adds the goroutineleak profile for waits the runtime can prove cannot resolve. An empty profile cannot rule out a worker stuck on a still-reachable queue.
- Read available [runtime metrics](https://pkg.go.dev/runtime/metrics) with `metrics.All()`. Take deltas of cumulative counters and histogram buckets over the same interval. Copy histogram data before reusing samples. Treat gauges as snapshots. Check for restarts. Compare runtime CPU classes with each other and use OS CPU time for process cost.

| Question | Useful signals |
| --- | --- |
| Is garbage creation the driver? | Δ `/gc/heap/allocs:bytes` per second and per success, Δ `/gc/cycles/total:gc-cycles` |
| Is GC disrupting request work? | Δ `/cpu/classes/gc/mark/assist:cpu-seconds`, Δ `/cpu/classes/gc/total:cpu-seconds`, trace overlap |
| Is the live graph growing? | `/gc/heap/live:bytes`, `/gc/heap/goal:bytes`, `/gc/scan/heap:bytes` |
| Are goroutines waiting to run? | `/sched/latencies:seconds` bucket deltas, runnable goroutines in trace, cgroup throttling |
| Is contention rising? | Δ `/sync/mutex/wait/total:seconds` per success, then mutex profile |

For HTTP clients, [httptrace](https://pkg.go.dev/net/http/httptrace) separates connection acquisition, reuse, DNS, dialing, TLS and first response byte. Include body consumption separately. For SQL, compare [DBStats](https://pkg.go.dev/database/sql#DBStats) WaitCount and WaitDuration deltas with in-use connections and database timings. Pool wait, query time and row decoding suggest different fixes. More connections may simply move the queue.
