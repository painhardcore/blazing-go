# What a second pass changed for Luna

The original four-task result remains **22/27**. A separate numerical review added evidence for two missed checks. With that addendum the same answer covers **24/27**. This measures the benefit of an extra review on familiar data. There was no new full-length model comparison.

| Check | First answer | Verified addition |
| --- | --- | --- |
| L2, completed work | Identified 24,000 pending writes | Commit throughput fell from 54,000 / 60 = 900/s to 48,000 / 60 = 800/s |
| U4, allocation cost | Said both workloads allocated less | Single events went from 13 to 4 allocations and batches from 1,296 to 522 |

The review used only the original observations. It changed neither recommendation. The [remaining checks](protocol.md) concern headroom against a scan reference and evidence for a specific fingerprint alternative. No extra credit was awarded for separate engineering experiments or for conclusions that required manual correction.

## What transferred

A separate simulated case used queue measurements over 30 and 90 seconds and a build that traded speed for memory. Luna correctly identified 380 versus 330 completions per second despite a higher total count, reconciled pending work in each run and quantified both build trade-offs. It scored 4/5. It gave the queue changes in totals and omitted the explicit growth rates of 10 and 30 per second.

A fresh attempt on the original tasks missed more checks. It edited code before collecting the baseline and needed help with working directories. Its post-edit timings could not establish improvements. The same numerical addendum supplies four observations missing from this answer, including the two decode times. This reuses the same calculations and is not an independent replication.

## Why the review is optional

Two broad review drafts attributed timings to an unidentified implementation. One also misread the block layout. The narrower [guide](../../references/review.md) separates arithmetic from experiments. The [package comparison helper](../../scripts/compare-packages.sh) builds one copy at a time and saves the direct output and raw samples. The original entry point, references and comparison script remain byte-for-byte unchanged. No further Astra or Sol run was made.

Two sets of scratch experiments compared a revised counter and a revised fingerprint loop with Luna's corresponding first solutions. All eight programs passed the independent tests on Go 1.24.13 and 1.27.1. The first solution in each pair was preserved. The ten-sample results below came from sequential runs on Linux amd64, Go 1.27.1, GOMAXPROCS=1.

| Case | First solution | Scratch candidate | Decision |
| --- | ---: | ---: | --- |
| Archived counter, CPU 3 | 26.27 µs | 777.87 µs | Reject the manual scan |
| Fresh counter, CPU 3 | 26.66 µs | 1,040.42 µs | Reject the manual scan |
| Archived fingerprint, 4 KiB, CPU 3 | 749.5 ns | 626.2 ns | Recheck |
| Archived fingerprint, 4 KiB, CPU 0 | 658.8 ns | 826.5 ns | Keep the original |
| Fresh fingerprint, 4 KiB, CPU 3 | 4.149 µs | 3.320 µs | Recheck |
| Fresh fingerprint, 4 KiB, CPU 0 | 4.299 µs | 3.935 µs | Inconclusive on repeat |

The CPU 3 run used the independent test harness and 150 ms samples. CPU 0 used submitted tests and 200 ms samples. CPU 1 also used submitted tests, with 100 ms samples. CPU 1 showed a 26.9% regression on the archived fingerprint and an inconclusive result on the fresh one. Test code, CPU and duration varied together. The results cannot establish which factor caused the difference.

The code experiments needed follow-up prompts. One narrative confused a percentage increase with a ratio. Another cited timings and significance values that disagreed with the saved output. Those narratives were rejected. Use the actual comparison reports for decisions. No speed improvement is claimed for the review. The final instructions for sharing a report were tightened after these trials and have not had a fresh model evaluation.
