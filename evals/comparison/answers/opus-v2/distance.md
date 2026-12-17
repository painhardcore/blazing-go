I'd ship the new `distance.go` plus two small build-tag files, `csa_on.go` and `csa_off.go`. The 4 KiB page case goes from about 8.7 µs to 0.44 µs (about 20× faster), every size from 7 bytes up is 36–96% faster, and nothing allocates any more. The one regression is empty input against empty input, about 3 ns slower. The API, the documented behaviour (overlapping inputs allowed, inputs never modified, `uint64` result), Go 1.24 support and standard-library-only are all unchanged, and there is no `unsafe` or assembly. Nothing is committed; the changes are in your working tree.

## Why the original was slow
A CPU profile of the 4 KiB case showed about 85% of the time in the two byte-at-a-time loops. The rest went to allocation and GC: every call allocated a buffer as long as the longer input (4 KiB per page call, 32 MiB per stream call).

## What changed
- **No allocation, and inputs are read 8 bytes at a time.** Each 8-byte word of `a` is XORed with the matching word of `b` and its set bits are counted. When one input is longer, its extra bytes are counted on their own (missing bytes still count as zero).
- **Leftover bytes (fewer than 8)** are handled by re-reading the last 8 bytes and ignoring the ones already counted, instead of looping byte by byte. Inputs under 8 bytes take a short path at the top of the function.
- **Inputs of 128 bytes or more** use a carry-save adder tree (the Harley-Seal technique). It merges 16 words with plain logic operations and does one bit-count per 128 bytes instead of sixteen. This matters because with Go's default amd64 build setting (`GOAMD64=v1`), every `bits.OnesCount64` call first checks at run time whether the CPU has a POPCNT instruction. That check, and the register spilling it causes, made a plain word loop slower.
- **The build-tag split decides which loop is used, at compile time.** With `GOAMD64=v2` or higher, the bit count is a bare instruction and the plain 4-word loop is faster, so the adder tree is compiled out. I checked the disassembly: the `v3` build has no adder-tree calls and no POPCNT checks.

Interleaved runs of the adder tree against the plain word loop (10 processes each):

| target | page | uneven | stream |
|---|---|---|---|
| amd64, default build | **−29%** | **−22%** | **−21%** |
| amd64 `GOAMD64=v3` | +41% | +61% | +10% |
| 386 | **−36%** | **−49%** | **−33%** |

So the adder tree only pays off when the bit count isn't a single instruction, hence the build-time choice.

## Results: original vs shipped
Default build, 10 interleaved processes each, benchstat, p=0.000 for every row. The machine is a shared VM, so individual runs vary by ±10–25%.

| case | original | shipped | change |
|---|---|---|---|
| tiny (13 bytes, supplied benchmark) | 26.3 ns | 15.6 ns | −41% |
| page (4 KiB) | 8,706 ns | 436 ns | −95% |
| uneven (64 KiB vs 8 KiB) | 77.0 µs | 6.2 µs | −92% |
| stream (32 MiB) | 86.4 ms | 6.1 ms | −93% |
| 7 bytes / 13 bytes / 64 bytes (added benchmarks) | 19.5 / 30.7 / 161 ns | 10.0 / 15.5 / 20.3 ns | −49 to −87% |
| 4 KiB vs 4,095 bytes, and 4 KiB vs empty | 9.3 / 8.8 µs | 0.45 / 0.40 µs | −95% |
| 1 byte | 7.9 ns | 8.0 ns | no measurable difference |
| **empty vs empty** | **6.5 ns** | **9.7 ns** | **+3 ns, a regression** |

Allocations dropped from 1 per call to 0 for every input over 32 bytes.

## Alternatives I measured and rejected
- **Plain 4-word loop only:** 20–30% slower on large inputs with the default build.
- **Splitting `Distance` into a small wrapper plus a helper**, to make tiny calls cheaper: no gain on 1–7 bytes and about 8% slower on 8–32 bytes.
- **Version without the under-8-byte short path:** 2–3 ns faster at 13 and 100 bytes, but 1-byte inputs were 40% slower than the original. I chose the version with no regression from 1 byte up.

## How close to the limit
- **Memory:** `bytes.Equal`, which reads both inputs with the runtime's vector instructions, takes about 92 ns on a 4 KiB pair and about 4.6 ms on the 32 MiB pair. So stream (6.1 ms) is close to memory speed.
- **Page (436 ns)** is held back by counting bits one word at a time. Closing that gap needs vector instructions, meaning assembly. That falls outside "portable, standard library only", so I didn't try it; I'd expect it to bring page down to roughly 100–150 ns.

## Correctness checks
`distance_diff_test.go` checks the new code against the original algorithm with:
- every pair of lengths from 0 to 80, filled with random, all-zero and all-ones bytes, from unaligned positions;
- length pairs up to 300 bytes, to cross the 128-byte adder-tree boundary;
- 2,000 overlapping slices of one buffer, and nil and empty inputs;
- a 1 MiB all-ones case for the largest possible count;
- a direct test of the adder-tree functions, so they are covered even in builds that compile them out;
- a check that inputs are never modified, and a fuzz target.

These pass with `GOAMD64=v1`, `v2` and `v3`, with `GOARCH=386`, and under `-race`. Fuzzing reached about 700k executions per 30-second run with no mismatch. One stale cached fuzz corpus stalled the fuzzer; a watchdog showed no slow call, and a fresh cache ran normally. `go vet` passes for arm64, arm, wasm, ppc64le, riscv64 and s390x.

The supplied benchmarks are unchanged. The new benchmarks are `BenchmarkDistanceShapes`, plus `BenchmarkReferenceEqual`, which only exists to measure the memory floor.

## Not checked
- **Real arm64, ppc64 or s390x hardware.** Only amd64 and 386 ran. Those targets use the adder tree, which is the right choice where bit counting is slow, but on arm64 it hasn't been measured. To check, run `go test -bench=Distance -count=10` there, then again with the adder tree switched off.
- **The Go 1.24 toolchain itself.** I tested with Go 1.27.1 and `go 1.24` in `go.mod`. The code uses no newer language features; the `amd64.v2` build tag has existed since Go 1.18.

## Recommended build-flag change (not applied)
Building with `GOAMD64=v3` makes this code a further 8–38% faster (page −19%, uneven −38%, stream −9%, tiny −25%). It requires CPUs from about 2015 or later, which matters if you ship binaries to unknown machines. It's worth testing in your build; I haven't changed any build settings.

To reproduce: build `old.test` from the original `distance.go` and `ship.test` from this version (each with `go test -c`), then run the skill's `compare.sh old.test ship.test '^BenchmarkDistance' 200ms`. My helper scripts are in `/tmp/distbench/scripts`.
