I’d ship the single-threaded AVX2 fast path. On the checked-in 1 MiB `BenchmarkTotal`, median time fell from **24.5 to 18.5 µs/op**, a **24.5% reduction** across seven runs on an AMD EPYC 7543. Both versions allocated zero bytes. The 1- and 16-byte cases took about 0.8 ns more per call.

The vector loop processes 128 bytes at a time and accumulates matches in vector registers before reducing them to a scalar count. Short blocks, tails, and systems without AVX2 use `bytes.Count`. The public API and per-block record semantics are preserved, with no external dependencies.

Tests passed in normal, race, and `purego` builds. The Linux arm64 fallback cross-compiled. The speedup is measured for the package benchmark, with importer-wide impact still unmeasured.