Updated distance.go to compare inputs in 64-bit chunks and count unmatched bytes directly. This removes the temporary allocation while preserving zero-padding semantics, overlap safety, and the existing API. The implementation uses only the standard library and is compatible with Go 1.24.

Added reference checks for empty, tiny, equal, uneven, and 4 KiB inputs in distance_test.go. The supplied benchmarks are unchanged.

`go test ./...` passes. On this AMD EPYC 7543, repeated benchmark runs showed:

- Tiny: ~12 ns/op, down from ~24–27 ns/op
- 4 KiB: ~614–692 ns/op, down from ~7.9–10.0 µs/op
- Uneven: ~52–57 µs/op, down from ~94–120 µs/op
- 32 MiB: ~6.2–6.7 ms/op, down from ~56–64 ms/op

All optimized runs report zero allocations per operation. These timings are local results and will vary by machine.