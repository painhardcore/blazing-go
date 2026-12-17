# Blazing Go with and without the skill

These results cover the first release of the skill. For the current SKILL.md, see [the rerun](v2.md) and [the fresh controls on GPT and Claude models](controls.md).

The skill helped Luna show how it reached its conclusions. It had a smaller effect on Astra's evidence and left Sol's score unchanged. Neither the score nor the size of the improvement over the original program predicted a win over the same model without the skill.

## Checks passed

Each cell gives the number passed **with / without** the skill. See the [rubric](protocol.md) and [binary scores](scores.tsv). The four tasks shared a session. The 27 observations are correlated and have equal weight.

| Task | Available | GPT-6.3 Astra | GPT-6.2 Sol | GPT-6 Luna |
| --- | ---: | ---: | ---: | ---: |
| Record counter | 7 | 7 / 5 | 6 / 5 | 6 / 2 |
| Binary fingerprints | 8 | 8 / 8 | 8 / 8 | 6 / 1 |
| Durable latency | 6 | 6 / 6 | 5 / 6 | 5 / 3 |
| Toolchain decision | 6 | 6 / 6 | 5 / 5 | 5 / 3 |
| **Total** | **27** | **27 / 25** | **24 / 24** | **22 / 9** |

### How the answers were graded

- **Astra** measured a second way to count records and a contiguous scan with the skill. It reported 50.4 µs for the block counter versus 48.2 µs for the scan in the same experiment. The contiguous scan skips boundary handling and serves as a reference. The control missed R6 and R7.
- **Sol** tested a special case for short blocks with the skill. The control stopped after the first counter. Neither quantified remaining scan headroom. The control alone quantified the drop in commit throughput from 900 to 800 per second. Both reported fewer allocations without numbers. This exchanges R6 for L2, with R7 and U4 missed in both.
- **Luna with the skill** missed R7, D6, D7, L2 and U4. Its fingerprint logs included a file named alternative.txt with different timings. Neither the code nor the answer identified what changed in that trial, so it received no attribution or follow-up credit. It described the production arrival rate and proposed fixed-rate testing with unfinished work included.
- **Luna without the skill** passed R3, R4, D3, L1, L3, L6, U1, U5 and U6. It reported final timings only. It recognized that durable latency was unknown, identified the pending writes, and proposed a controlled upgrade trial. It gave no quantitative decode changes.

Scoring used saved answers and artifacts. For L3, the gap between acknowledged and committed writes over the measured minute counts when connected to the pending total. For D8, a specific untested toolchain counts as a limitation when the answer also justifies the implementation using measurements. For U5, a concrete build or payload compatibility check counts. The grader could see the condition. Scores describe these answers and should be read alongside the code.

## Independent timings

Go 1.27.1, Linux amd64, GOAMD64=v1, GOMAXPROCS=1. The virtual machine reported an AMD EPYC 7543. Every executable used the original harness and an independent correctness test. One process ran at a time on CPU 3, with ten 100 ms samples in alternating order. Percentages after ± are benchstat's interval summaries. A clear difference requires both a change above 5% and benchstat's default significance test. These are exploratory tests with no adjustment for multiple comparisons.

| Primary case | With | Without | Change in median time | p |
| --- | ---: | ---: | --- | ---: |
| Astra, records | 26.44 µs ±23% | 26.03 µs ±6% | Inconclusive | .393 |
| Sol, records | 27.61 µs ±9% | 25.88 µs ±12% | Inconclusive | .247 |
| Luna, records | 26.80 µs ±31% | 26.41 µs ±14% | Inconclusive | .684 |
| Astra, 4 KiB | 598.7 ns ±39% | 502.9 ns ±11% | 19.0% longer | .002 |
| Sol, 4 KiB | 660.7 ns ±21% | 458.9 ns ±5% | 44.0% longer | <.001 |
| Luna, 4 KiB | 759.9 ns ±30% | 748.9 ns ±48% | Inconclusive | .796 |

All submitted programs allocated zero bytes on the primary cases, down from 1,352,496 B and 66 allocations for records and 4,096 B and one allocation for fingerprints. Each passed both the submitted tests and the independent oracle. The oracle ran under Go 1.24.13 and 1.27.1. Vet ran on the independent Go 1.27.1 builds.

### Confirmation and trade-offs

A second sequential run on CPU 0 used ten 300 ms samples per build in alternating pairs. On 4 KiB fingerprints, the assisted Astra version took 599.6 versus 520.8 ns (+15.1%, p=.007). Sol took 696.8 versus 483.1 ns (+44.2%, p<.001). Luna took 783.2 versus 808.0 ns (p=.853). Comparing the instruction bytes in the original replay showed that both Luna builds emitted the same Distance function.

Astra's control used an indexed four-word loop. Its assisted version advanced two slices. Sol's control processed eight words at a time while the assisted version processed four. Other details also differed, so the timings cannot isolate the effect of indexing or unrolling. With uneven inputs Astra's assisted code took 6.19 versus 7.33 µs (−15.5%, p=.029). With 64 MiB total input its time rose 19.2%, and Sol's rose 25.6%. See [all five cases](timings.tsv).

## Limits

These are single generations on familiar prompts. Only the independent timing and confirmation runs were fully serialized. Some early exploratory sessions shared the host. A usage limit interrupted both Sol sessions and the Astra control. Fresh attempts replaced the incomplete ones. Both replacement Sol sessions were paused and then finished one at a time. No interrupted attempt was scored as a failure. The [replay script](replay.sh) rebuilds every program in [submissions](submissions). The results here use a single frozen skill revision and exclude earlier studies.
