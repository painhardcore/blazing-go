**Ship the direct, allocation-free implementation** in distance.go. It XORs shared bytes in portable 64-bit words, uses a short byte loop for tiny inputs, and popcounts any unmatched suffix separately. It preserves the API and behavior, including treating missing bytes as zero.

On Linux/amd64 with Go 1.27.1, the supplied benchmarks compared the original and final binaries across 10 fresh processes. Median time and the benchstat spread:

| Case | Original | Final | Final allocations |
|---|---:|---:|---:|
| 13-byte tiny | 28.48 ns ±15% | 19.55 ns ±11% | 0 |
| 4 KiB | 8.61 µs ±12% | 619 ns ±64% | 0 |
| Uneven, 65,539 vs 8,191 bytes | 96.7 µs ±15% | 9.96 µs ±6% | 0 |
| 32 MiB | 106.2 ms ±8% | 7.33 ms ±6% | 0 |

The original allocated one buffer per call: 4 KiB, 72 KiB, and 32 MiB for the three larger cases. CPU and allocation profiles showed `Distance`’s buffer work and popcount loop dominated. The final removes those allocations and avoids the copy and extra scan.

I measured competing byte and word loops. On 4 KiB, the byte-loop reference took about 5.2–5.7 µs; on the uneven pair, about 108–121 µs. A simpler one-accumulator word reference was around 642 ns on 4 KiB and 9.2 µs uneven, close to the shipped implementation’s measured times. I also compared one, two, and four accumulators: two showed no clear advantage; one was faster overall, though slower than four accumulators on the uneven case. I chose the simpler one-accumulator loop for the better overall result.

The new differential test checks 2,000 seeded random length pairs and offset slices against a byte reference. `go test ./...` passed, `GOARCH=386 go test -c` cross-compiled, and `git diff --check` passed. Running the 386 test binary isn’t supported by this environment (`bad system call`). Go 1.24 and other architectures were not run.

Reproduce the supplied benchmark comparison with:

```sh
go test -c -o old.test .
# Preserve old.test before editing distance.go.
go test -c -o final.test .
sh <blazing-go-skill-dir>/scripts/compare.sh old.test final.test '^BenchmarkDistance$' 150ms
```