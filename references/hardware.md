# How much faster could it get?

A useful limit changes what you try next. First remove avoidable work. Counting delimiters requires examining the relevant bytes, but building a list of every field is optional. A search that can exit early may not need a full pass. Recalculate the work after changing the algorithm.

## Bound the gain in the caller

For a serial path where a fraction f of elapsed time improves by a factor s, the estimated speedup is

    1 / ((1 − f) + f / s)

For example, halving a stage that accounts for 20% of sequential elapsed time saves 10% overall. Even deleting it saves at most 20%. These are illustrative calculations. Use measured fractions from the same workload. CPU sample share can estimate CPU savings but cannot stand in for wall time in a concurrent service. Use spans on the critical path. Do not apply this formula to a percentile or sum the p99s of fan-out calls.

Under stable load, CPU capacity in successes/s is at most available CPU seconds/s divided by observed CPU seconds/success **if cost stays constant**. Check connection limits, downstream quotas, serial sections and queue growth. Competition and retries change the cost near saturation. Verify with a load sweep.

## Estimate a kernel limit

For overlapping resources, start with the largest of the applicable time estimates. Add costs only where a dependency forces them to run sequentially. This adapts the [Roofline model](https://docs.nersc.gov/tools/performance/roofline/) to the specific operation.

| Constraint | Estimate | Validate with |
| --- | --- | --- |
| Transfer | unavoidable bytes / sustainable bytes per second | matching read, copy or write kernel |
| Computation | required operations / sustained operations per second | same instruction mix, independent inputs and vector width |
| Dependency chain | serial steps × latency per step | dependent loads or arithmetic versus independent chains |
| I/O | required round trips × latency, or payload / sustained rate | local replay, device timings and remote spans |

Keep units consistent. Decimal GB/s equals bytes/ns. Report time relative to the reference and the assumptions. Measured reference throughput is evidence of what this setup achieved. A different implementation can beat it. A theoretical peak gives an optimistic bound only when the assumed work and resource apply.

### Calibrate on this machine

1. Measure the best available standard library primitive or a minimal control that isolates the limit. Use the same binary settings, CPU budget, input size, alignment, access pattern and cache state. Consume the result. Inspect suspiciously fast controls for eliminated work.
2. Count reads, writes and intermediates. Distinguish application payload from memory traffic. A copy reads and writes, and stores may cause extra traffic. A read-only count and a copy with the same SetBytes value are different controls.
3. Sweep working sets from hot buffers to a rotating set larger than the last-level cache when production streams data. Pre-touch memory for steady state. Keep page faults in a cold-start measurement. Vary stride or independent chains for pointer-heavy workloads. Socket placement, NUMA first touch and shared bandwidth matter at scale. [STREAM](https://www.cs.virginia.edu/stream/ref.html) measures sustained streaming bandwidth for specific kernels.
4. If the operation is far slower than the control, use profiles, disassembly or counters to decide whether another pass, dependency, branch, cache miss or call overhead explains the gap. If already close, compare the cost of the wrapper, dispatch and tails. A large input can hide a regression on small calls.

For example, a hypothetical one-pass scan of 1 MiB at 32 GiB/s takes about 30.5 µs. A measured time of 61 µs would be about twice that reference. It would **not** prove half the time is recoverable. Check whether computation overlaps transfers and whether the control touched the same cache level.

## Inspect the machine code

Run from the suspect package. Use the project's real optimization flags and inspect the caller if the callee was inlined. The diagnostics below describe the current compiler, not language guarantees.

```sh
d=$(mktemp -d)
go build -gcflags='-m=2' . 2>"$d/decisions.txt"
go build -gcflags='-d=ssa/check_bce/debug=1' . 2>"$d/bounds.txt"
go test -c -o "$d/pkg.test" .
go tool nm "$d/pkg.test" | rg 'Decode|Benchmark'
go tool objdump -s 'codec\.Decode$' "$d/pkg.test"
```

Look for allocation calls, memmove, interface dispatch, repeated checks, spills, branches and the actual instructions chosen. “Found IsInBounds” identifies a check still present at that compiler pass. Verify the hot loop in the binary. A missing symbol may be inlined or dead. Use a matching executable with symbols. See [compiler diagnostics](https://go.dev/src/cmd/compile/README) and [objdump](https://pkg.go.dev/cmd/objdump).

### Check the work inside the loop

- **Byte loads.** For fixed-width binary data, compare an explicit `encoding/binary` load with manual shifts on the same aligned and unaligned inputs. Both can compile to one load while leaving different bounds checks. Inspect the branches leading to panic paths. Counting static panic sites alone cannot tell you the cost.
- **Loop invariants.** Check where masks, lookup tables and conversion constants are built in the final assembly. An inlined helper can still reconstruct a table on every iteration. Try constructing it once per call and passing it into the loop. Confirm the instructions moved and remeasure. Include small inputs that pay setup without enough iterations to amortize it.
- **Remainders.** Distinguish an at-most-one-word cleanup from an unmatched input region of arbitrary length. Measure these regions separately if the input distribution can make either one dominate. Keep a portable path for unsupported hardware and check both paths with the same oracle.

### Linux hardware counters

When permitted, warm up and choose a fixed iteration count long enough to dominate startup. Confirm the same number of operations in each process. Replace the illustrative count for the actual workload.

```sh
GOMAXPROCS=1 perf stat -r 5 -e cycles,instructions,branches,branch-misses \
  "$d/pkg.test" -test.run='^$' -test.bench='^BenchmarkDecode$' -test.benchtime=100000x
```

[perf stat](https://man7.org/linux/man-pages/man1/perf-stat.1.html) sees the process, including startup, runtime and setup. Compare cycles, instructions and misses **per completed operation**. IPC alone is not a goal. Check counter availability, multiplexing and virtualization. Use smaller event groups when coverage is low. Generic cache misses are not a DRAM byte count. Prefer hardware-specific events when available. For native, kernel or cgo costs, consider perf record with call stacks and matching symbols. On macOS use Instruments when available. If counters are denied, keep system policy intact and use controlled size, stride and concurrency sweeps.

## When scalar Go is still the limit

Inspect specialized standard library paths first. For branch-heavy loops compare realistic distributions. For reductions, test independent accumulators where arithmetic permits regrouping. Measure tails, crossover size and code size. Confirm instruction selection on every supported target you claim.

[Go 1.26](https://go.dev/doc/go1.26) introduced experimental architecture-specific SIMD. [Go 1.27](https://go.dev/doc/go1.27) adds experimental portable SIMD and revises the architecture APIs. Check the actual release and [experiment status](https://go.dev/blog/simd-experiment). These releases require `GOEXPERIMENT=simd`. An experiment is a separate build decision. [Architecture-specific operations](https://go.dev/blog/archsimd) require appropriate feature checks. Raising [GOAMD64](https://go.dev/wiki/MinimumRequirements) or another architecture baseline can prevent startup on older machines.

Compare any authorized specialized path against the best portable version. Include dispatch cost, zero and short lengths, every tail around the vector width, misalignment, page boundaries, overflow and aliasing. Never read beyond valid memory. Cross-compilation checks buildability only. Keep the fallback exercised on actual hardware.
