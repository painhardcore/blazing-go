I’d ship the zero-allocation implementation in distance.go. It reads both inputs directly, XORs and counts bits in 128-byte blocks, and counts the longer input’s suffix against implicit zeros. Inputs of up to 16 shared bytes take a short path that skips the block loop.

The supplied benchmarks were unchanged. These are medians from six runs on one pinned AMD EPYC 7543 core with Go 1.24.0.

| Case | Before | After | Speedup |
|---|---:|---:|---:|
| Tiny | 50.11 ns | 11.23 ns | 4.5× |
| 4 KiB page | 7.13 µs | 343 ns | 20.8× |
| Uneven | 73.85 µs | 5.55 µs | 13.3× |
| Stream | 74.71 ms | 4.64 ms | 16.1× |

All four cases went from one allocation per call to zero. The 128-byte loop performed well across the measured workloads, while the short path kept tiny calls from paying for that unrolling.

The API and input contract are preserved, including overlapping slices and input immutability. Correctness tests passed on amd64, including under the race detector and with hardware popcount disabled. Linux builds succeeded for arm64, s390x, and 386. The local 386 test run was blocked by a bad-system-call signal.