I'd ship no change. `Total` is already about as fast as a single core can scan memory, and nothing I could write with only the standard library beat it.

**Measurements** (Go 1.27.1, AMD EPYC 7543, the repo's `BenchmarkTotal`, 1 MiB split into 32 KB blocks):

| Version | Time per 1 MiB | Throughput |
|---|---|---|
| Current `Total` (uses `bytes.Count`) | ~25 µs | **~41 GB/s**, 0 allocs |
| Hand-written pure-Go version (8 bytes at a time) | ~305 µs | ~3.4 GB/s |

**Why the current code is hard to beat:**
- When you search for a single byte, `bytes.Count` hands off to an assembly routine in Go's runtime that checks 32 bytes per instruction using the CPU's vector instructions. At ~41 GB/s that's roughly 1.2 bytes per clock cycle, which is near the speed limit of reading from the CPU cache. Code written in ordinary Go can't use those instructions, so my hand-written version came out about 12× slower. I tested it in a scratch directory and then deleted it.
- The rest of the function costs nothing measurable: the loop over blocks, the length check, and the one-byte check at the end.
- Two other options I rejected:
  - **Splitting the work across goroutines** would change how the function uses threads and adds startup overhead per call, which is comparable to the whole 25 µs on input this size. It only helps with very large inputs, and that decision belongs to the importer, not the library.
  - **Skipping the per-block call** to `Count` gains nothing, because the compiler already inlines that call.

**What I'd look at instead,** since `Total` showing up in the profile probably reflects how it's called rather than its own speed:
1. **Repeated counting:** whether the importer counts the same blocks more than once (for example, once for progress and again for validation). If it does, count once and reuse the number, or count while reading.
2. **First touch of the data:** whether `Total` is the first code to read freshly loaded or memory-mapped data. If it is, the profile charges it for page faults and cache misses, and that cost would just move to whatever reads the data first.
3. **Throughput of the caller:** compare the bytes counted per second in the real program with ~40 GB/s. If it's much lower, the time goes to memory or I/O, not to `Total`.

If you can share the importer's profile or the code that calls `Total`, I can find where the time actually goes.
