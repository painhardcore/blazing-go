# Choose a change from the profile

Use the section that explains the observed cost. Predict a movement in time, bytes, instructions, lock delay or completed work. If the prediction fails, revisit the cause before adding complexity.

## Repeated work and data layout

- **Growth with input size.** Double size while controlling cardinality, duplicate rate and distribution. Check nested scans, repeated concatenation, repeated decode and repeated slice removal. Compare one pass, indexing, compaction or selection. Include index construction, updates and retained memory in the comparison. Preserve stable ordering and duplicate semantics.
- **Map and hash cost.** Reduce lookups and key construction. Compare dense slices for bounded IDs, sorted slices for small read-mostly sets and maps for sparse keys. Avoid capacity hints derived from untrusted sizes. Preserve collision resistance. [Go 1.24 changed the map implementation](https://go.dev/doc/go1.24), so remeasure old crossover assumptions.
- **Poor locality.** Separate hot fields from rarely read payloads. Compare contiguous values, indices and pointer graphs. Check actual padding and cache behavior before reordering fields. Account for extra copies, GC scanning, wire order, atomic alignment and positional literals. Avoid inferring false sharing from adjacent fields alone.
- **Parsing and formatting.** If the caller needs one field, try Cut or IndexByte before tokenizing everything. Compare bytes and strings operations on the original representation. Consider strconv.Append* into caller-owned space for repeated formatting. Check Unicode, malformed data, escaping, separators, numeric limits and error identity. Replacing a general parser requires evidence that every accepted input still works.

## Allocation, lifetime and GC

Start from an allocation stack and inspect the caller. Check compiler decisions with [the hardware guide](hardware.md). An escape report describes a possibility in that compilation. Confirm the number and size of allocations in the workload. [Stack allocation changes](https://go.dev/blog/allocation-optimizations) make folklore about make, append and pointer returns particularly version-sensitive.

| Evidence | First experiment | What to verify |
| --- | --- | --- |
| growslice or repeated copies | Reserve a credible size or append directly into the final buffer | Tiny inputs, overestimation, worst-case retention |
| Conversion or formatting hot spot | Keep one representation, append directly, move conversion to the boundary | Caller ownership and escape behavior |
| Large live arrays after a burst | Copy the small surviving part, discard oversized scratch space | Lower post-GC heap and RSS over repeated bursts |
| Pointer-rich live graph | Compact related objects or store indices into contiguous data | Scan bytes, locality, update complexity and lookup cost |
| Repeated expensive temporary objects | Try local reuse before a bounded retention policy with sync.Pool | Contention, misses after GC, burst memory and zeroing costs |

A [subslice can keep its full backing array alive](https://go.dev/blog/slices-intro). Limiting capacity does not release it. Clear obsolete pointer slots in owned storage when compacting manually. Check the project's [slice helper semantics](https://pkg.go.dev/slices#Delete). Never let a returned slice, string or asynchronous consumer outlive a reused buffer. [sync.Pool](https://pkg.go.dev/sync#Pool) may discard items at any time and provides no hard size bound. Reset state, exclude oversized buffers and prevent sensitive data crossing requests.

Use the [GC guide](https://go.dev/doc/gc-guide) to relate allocation rate, live bytes, roots, scan work and CPU. A rough steady-state heap goal without a binding limit is live heap + (live heap + roots) × GOGC/100. Compare the observed goal and cycle frequency. Smaller live heap can also reduce the allocation budget. Check GC assists and latency alongside pauses.

For a service that owns its runtime settings, sweep one setting at a time under a realistic memory ceiling. Higher GOGC normally trades more memory for fewer cycles. GOMEMLIMIT is a soft runtime memory limit, approximately Sys − HeapReleased. Leave measured room for native allocations, mapped files and other consumers counted by the container. A limit near the live set can cause heavy GC and still be exceeded. Never tune a library by changing global GC policy.

## Contention, scheduling and I/O

For shared batch updates, isolate representation cost from synchronization. Measure a simple representation under the original lock, then compare aggregating privately and committing once. If keys have a small fixed domain, include a direct array as the simple control. Charge its full size to every instance, including idle ones. Check the memory cost of scratch space per concurrent call. Sweep batch sizes before introducing a threshold. Check snapshots during writes, since correct final totals can hide partially visible commits.


- Measure serial performance and scaling at fixed total work. Check [effective GOMAXPROCS](https://pkg.go.dev/runtime#GOMAXPROCS), CPU affinity, actual cgroup quota and throttled time. [Go 1.25](https://go.dev/blog/container-aware-gomaxprocs) introduced quota-aware defaults and updates. Module language version, GODEBUG and explicit overrides matter. CPU quota is a time budget. A burst can spend it before the period ends.
- If lock delay dominates, try moving unrelated work out of the critical section, aggregating locally or publishing immutable snapshots. Keep check-and-act operations atomic. Shard only after measuring key skew. Compare a hot key with distributed keys and include merge cost.
- If runnable delay or channel traffic dominates, batch work or bound workers. Sweep chunk size and queue depth. Count goroutines, CPU seconds, queue age, memory and tail latency. Verify cancellation, shutdown, error propagation, delivery order and fairness under a slow consumer. A larger buffer can conceal overload.
- For I/O, count calls and bytes. Batch small operations while preserving flush errors and durability. Check short reads, simultaneous data and error, partial writes and token limits. Preserve [io.Copy dispatch](https://pkg.go.dev/io#Copy) through WriterTo and ReaderFrom when wrapping streams. Reuse transports and connections where ownership permits. Measure pool waits before raising limits.
- For cgo, measure crossings and native time separately. Batch only if memory ownership, pinning and latency remain sound. A Go heap profile cannot account for native allocations.

## Toolchain and build choices

Check [release history](https://go.dev/doc/devel/release) and the project's compatibility window. Target the release that changed the measured path. Examples worth **testing** include [Go 1.25](https://go.dev/doc/go1.25) for some variable-sized slice allocations, [Go 1.26](https://go.dev/doc/go1.26) for GC marking and additional stack allocation, and [Go 1.27](https://go.dev/doc/go1.27) for small allocations and encoding/json decoding. Verify behavior including JSON errors. Changing the Go compiler and migrating to a new JSON API are separate experiments.

1. Choose exact supported patch releases. Use installed binaries or, when downloads are authorized, [pin GOTOOLCHAIN for each command](https://go.dev/doc/toolchain). For example, with `old` and `new` set to full toolchain names such as `go1.26.12` and `go1.27.5` and a temporary directory `d`:

   ```sh
   GOTOOLCHAIN="$old" go test -c -o "$d/old.test" .
   GOTOOLCHAIN="$new" go test -c -o "$d/new.test" .
   go version -m "$d/old.test"
   go version -m "$d/new.test"
   ```
2. Keep source, module directives, dependencies, flags, PGO input, machine and workload fixed. Check version-specific build tags and [compatibility defaults](https://go.dev/doc/godebug). Run focused tests on both. Use the [interleaved comparison](benchmarking.md). If code also changed, compare original and candidate under each toolchain to separate effects.
3. Recommend installing a specific supported version when the gain is reproducible and relevant, or when it is required to test a feature tied to the measured bottleneck. Clearly distinguish a recommendation to test from a rollout recommendation. Give the observed effect and cost, or state why measurement is still needed. Preserve the supported minimum and global defaults unless changing them is in scope.

For [profile-guided optimization](https://go.dev/doc/pgo), first check whether the main package has a default.pgo or explicit profile. Compare the real baseline with an authorized candidate built using `go build -pgo=/path/to/representative.pprof`. Use `-pgo=off` as a separate control. Train on representative CPU profiles, validate on a held-out workload and include build cost and binary size. A hot microbenchmark can distort whole-program choices. Recheck after code or traffic changes.

## Validate risky changes

Run focused tests first. Differential-test a fast path against the original on boundaries and randomized inputs. For concurrency changes use the [race detector](https://go.dev/doc/articles/race_detector) on exercised paths separately from timing. Check liveness under cancellation and overload. For [unsafe.Pointer](https://pkg.go.dev/unsafe#Pointer), justify lifetime, alignment, bounds, aliasing and GC visibility. Review assembly against the [Go assembler guide](https://go.dev/doc/asm). Use vet and relevant checkptr or sanitizer runs where supported. Passing checks alone cannot prove safety.
