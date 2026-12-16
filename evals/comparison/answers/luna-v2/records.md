Ship the `bytes.Count` implementation in records.go. It counts LF bytes directly, then adds one for a nonempty block that does not end in LF. That preserves empty-block handling, trailing-LF behavior, binary input, and per-block counting without converting or splitting the data.

On `BenchmarkTotal`, the original measured about **751 µs/op** across the 10-process comparison; the new version measured **25.73 µs/op** (−96.57%). Allocations fell from **66 and 1.29 MiB/op** to **zero**. Five-run samples for the new version ranged from 25.2 to 27.1 µs/op. The mixed tiny/binary benchmark measured 2.27–2.39 µs/op.

`bytes.Count` beat a byte-at-a-time loop on the 1 MiB reference input: about 24 µs/op versus 566–676 µs/op. A single `bytes.Count` over the full reference input measured 23.4–24.7 µs/op, putting `Total` roughly 5–10% above that scan floor; per-block call overhead accounts for part of the gap.

`go test ./...` passed, including added random-length checks. `BenchmarkTotal` remains intact. Measurements were on linux/amd64 with Go 1.24; other architectures and supported Go versions were not checked.