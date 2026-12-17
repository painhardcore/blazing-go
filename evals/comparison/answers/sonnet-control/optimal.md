**I wouldn't ship a change to `Total`. It's already about as fast as standard-library Go can make it, and I left the code as it is.**

I benchmarked it with the existing `BenchmarkTotal`: 1 MiB split into 32,749-byte blocks, Go 1.27.1, amd64 on an EPYC 7543.

- **Throughput:** about 24.7 µs per call, or roughly 42 GB/s.
- **Allocations:** 0 B/op and 0 allocs/op.

**Why there's little left to gain:**
- `Count` calls `bytes.Count` with a one-byte separator. That goes to the runtime's assembly routine, which uses AVX2 and popcount.
- At 42 GB/s it's running near cache bandwidth. Each 32 KB block spends roughly 0.75 µs in the counting loop, so the per-block overhead in `Total` (the loop, the empty check and the trailing-byte check) is negligible.
- A hand-written pure-Go loop, even a word-at-a-time (SWAR) trick, would be several times slower than that assembly.
- Splitting blocks across goroutines would break the "standard library, same semantics" constraint in spirit. It would also cost more in scheduling than the 25 µs of work it saves, unless the importer's blocks are far larger than this benchmark's.

**Why `Total` may still show up in the profile:** the profile probably reflects how much data the importer feeds it, not how slow the function is. Three things to check:
- **Repeated counting:** if the importer calls `Total` or `Count` on the same data more than once, for example once to size a slice and again to report progress, counting once and reusing the result would remove the cost.
- **Block size:** if production blocks are much larger than 32 KB, they fall out of L2 and the counting becomes memory-bound. Then the only fix is fewer passes over the data, for example counting while the data is already being read or parsed.
- **Profile realism:** with 42 GB/s throughput, `Total` should be a tiny slice of any real import that parses or stores the same bytes. If it's a large share, I'd suspect the profile is dominated by sampling of a hot loop or the benchmark isn't representative.

If you can share the profile, or the importer code that calls `Total`, I can look for the redundant passes. I expect that to give a bigger win than anything inside this function.
