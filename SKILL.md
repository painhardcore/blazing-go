---
name: blazing-go
description: Profile and optimize Go (Golang) runtime performance with reproducible benchmarks. Use whenever someone wants Go code faster or leaner (slow functions, throughput or latency regressions, allocation churn, GC pressure, lock contention, goroutine stalls) or asks why Go code or a Go service is slow, even if nothing has been measured yet. Measures first, pushes the bottleneck toward the hardware limit, and stops at correctness, safety and scope limits.
---

# Blazing Go

Make the measured bottleneck as fast as safe Go allows, or as fast as the hardware allows when the caller asks for maximum speed, without changing behavior or weakening security. Do not stop at the first win. Among candidates within noise of each other, keep the simplest; more code is acceptable when it buys a gain beyond the noise.

## Explain or diagnose without editing

A question such as "why is this slow?" or "did this fix p99?" authorizes reading and measurement, not edits. Stop once the cause is supported: one profile, or two or three small sizes that show the growth rate. Do not run a slow case at full size; extrapolate and say so. Separate observations from hypotheses and name the measurement that would settle the rest. With no access to run anything, do the arithmetic on the numbers given, with units.

## Optimize in three measured steps

1. **Baseline before editing.** Read the hot path and callers. Build the original test binary first, so the baseline survives your edits:
   ```sh
   d=$(mktemp -d)   # outside the repo
   go test -c -o "$d/old.test" .
   "$d/old.test" -test.run='^$' -test.bench='^BenchmarkX$' -test.benchmem -test.count=5
   ```
   Add the cases the caller names (tiny, uneven, binary, burst, other GOMAXPROCS) as new benchmarks if they are missing; leave supplied benchmarks unchanged.
2. **Find the cost, then measure a reference and estimate the floor.** Profile before choosing a change:
   ```sh
   "$d/old.test" -test.run='^$' -test.bench='^BenchmarkX$' -test.cpuprofile="$d/cpu" -test.memprofile="$d/mem"
   go tool pprof -top "$d/old.test" "$d/cpu"; go tool pprof -top -sample_index=alloc_space "$d/old.test" "$d/mem"
   ```
   Use `go build -gcflags='-m'` for escapes and `go tool objdump -s 'pkg\.Func$' "$d/new.test"` for the inner loop. Then measure a reference kernel on the same bytes and sizes: the best standard-library primitive for that access pattern (`bytes.Count`, `bytes.IndexByte`, `copy`, `binary.LittleEndian.Uint64` plus `bits.OnesCount64`). It is a speed to beat, not the floor; matching it does not end the search. Estimate the floor from the hardware bound for the work (bytes per cycle, memory bandwidth) with the [hardware guide](references/hardware.md), and report the gap to both.
3. **First candidate, then a competing one.** Remove unnecessary work first (allocations, copies, conversions, repeated scans). Run focused tests and remeasure. Then measure at least one different implementation or the reference kernel against the current best, on the primary input and on the input that improved least. Keep each supported gain, re-profile, and continue until the target is met, the gap to the hardware floor is within noise, no candidate allowed by the lines below beats the current best, or the next candidate crosses a line. Say what you did not try and its expected gain.

The original is always a candidate. If no allowed candidate beats it beyond noise, or a change wins only on inputs you invented rather than the caller's workload, keep the original and report the measurements.

## Decide with a fair comparison

Build the candidate binary as `"$d/new.test"`. Run the comparison script from this skill's directory; it interleaves ten fresh processes per binary and runs benchstat:
```sh
sh <skill-dir>/scripts/compare.sh "$d/old.test" "$d/new.test" '^BenchmarkX$' 200ms
```
If benchstat is missing, report sample count, median and range per case. A tilde or overlapping ranges is not a win. Pin with `taskset -c N` when the machine is shared. Never quote a speedup from a single run or a noisy baseline. Speedup is old/new; time saved is 1 − new/old.

## Choose changes from evidence

| Observed cost | Try first | Check |
| --- | --- | --- |
| `mallocgc`, `growslice`, `memmove` from conversions | Work on `[]byte` directly, append into one presized buffer, `strconv.Append*` instead of `fmt` | Ownership, aliasing, empty vs nil results |
| Byte-at-a-time loop | Standard-library kernels (`bytes`, `strings`), 8-byte words via `encoding/binary` and `math/bits`, independent accumulators | Tails, lengths 0–17, unaligned offsets, overlapping inputs |
| Map lookups on small dense keys | Array or slice indexed by key | Memory per instance, zero value |
| Lock wait (block/mutex profile) | Shorter critical section, aggregate locally then commit once, shard after measuring skew | Atomic batches, consistent snapshots, `-race`, one P and deployed GOMAXPROCS |
| Retained heap, GC CPU | Fewer pointers, copy small survivors out of large buffers, bounded `sync.Pool` | Post-GC heap, burst memory, data leaking across requests |
| Waiting at low CPU | Execution trace (`-test.trace`), batch I/O, bound workers | Ordering, cancellation, backpressure, flush errors |

The [technique guide](references/techniques.md), [benchmarking guide](references/benchmarking.md), [diagnostics guide](references/diagnostics.md) and [hardware guide](references/hardware.md) have detail for each row.

## Push within these lines

Push as far as these lines allow. Report a candidate that crosses one with its measured gain instead of shipping it.

- **Behavior.** Keep APIs, errors, ordering, nil and empty distinctions, numeric results, input immutability and ownership. Differential-test against the original on random and adverse inputs, not only the supplied tests.
- **Safety.** Default to safe, portable Go. When the caller asks for maximum speed ("as fast as you can", "push to the hardware limit") and one kernel dominates the profile, finish the best safe version, then write and measure an `unsafe`, assembly or `GOEXPERIMENT` candidate against it; an expectation of no gain is not a measurement. Keep it only when it wins beyond noise, with a portable fallback and tests of both paths. When the caller asks only for a speedup, or for safe or portable code, do not write such code; report the remaining gap to the hardware floor and the gain you expect from it. "Standard library only" rules out third-party modules, not assembly.
- **Security.** Never weaken validation or hash-flooding resistance for speed.
- **Resource contract.** In library code do not add goroutines, global state, or process-wide settings (GOMAXPROCS, GOGC, GOMEMLIMIT); report the measured gain instead.
- **Scope.** New dependencies, toolchain upgrades, PGO and build flags need authorization. Otherwise measure or estimate the gain and recommend it, distinguishing "test this version" from "roll it out".

## Report the decision

Lead with what to ship and why. Include the bottleneck and the evidence for it, baseline and final with sample count and spread, allocations, the competing candidate and why it lost, the gaps to the reference kernel and the hardware floor, correctness checks, reproducible commands, and unchecked platforms and Go versions.
