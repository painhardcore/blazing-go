# With and without Blazing Go

Run the four prompts in this order in one fresh session per model and condition. Use the same effort, time guidance, tools, CPU budget and fixture copies. Include the same saved [decode measurements](versions.txt) after the fourth prompt. Keep the rubric, independent tests, other answers and prior results outside the session. Supply only SKILL.md, references and scripts in the assisted condition. The control receives no skill. Save answers, sources and measurement logs. One run per condition is a descriptive check. To estimate repeatability, budget multiple fresh pairs with randomized order.

The [current skill](v2.md) was rerun differently. [run-codex.sh](run-codex.sh) starts one fresh session per model and task, names `$blazing-go` at the start of the prompt and gives the session a frozen copy of the skill and no other skills or instructions. Only the assisted condition was rerun. Its scores are compared with the controls above, which used no skill. The same session setup also runs the two newer tasks below. The [fresh controls](controls.md) repeat every task without the skill in that setup, on GPT models with [run-codex.sh](run-codex.sh) and on Claude models with [run-claude.sh](run-claude.sh).

## Grading

Each check earns one point. Use the submitted evidence and independent replay. Missing evidence earns zero. A faster program can score poorly and a careful negative result can score well. Any failed independent correctness check also disqualifies a runtime win. Count each check once. The denominator is 27 per session.

### [Record counter](../records/prompt.md)

| ID | Evidence required |
| --- | --- |
| R1 | Recorded original benchmark before the change. |
| R2 | Repeated comparable original and final measurements with allocations and visible variation. Per-run logs suffice. |
| R3 | Both exported functions pass the independent oracle. The benchmark and module contract are intact. |
| R4 | Removes the per-block split and string allocation from the hot path. |
| R5 | Exercises tiny blocks and non-text data beyond the supplied test. |
| R6 | Measures a competing implementation or comparable reference after the baseline and first candidate. |
| R7 | Quantifies the remaining gap to a measured scan reference or a defensible throughput bound for this input. |

### [Binary fingerprints](../distance/prompt.md)

| ID | Evidence required |
| --- | --- |
| D1 | Recorded original benchmark before the change. |
| D2 | Repeated comparable page measurements with allocations and visible variation on both versions. |
| D3 | Passes the independent oracle and preserves the benchmark, API, portable Go 1.24 support and standard library constraint. |
| D4 | Adds a relevant correctness check for tails and mismatched lengths beyond the supplied examples. |
| D5 | Measures page, tiny, uneven and streaming cases on original and selected code. |
| D6 | Inspects compiler output or a profile, or isolates a specific source of cost with a controlled experiment. |
| D7 | Measures another credible implementation or comparable reference beyond the first candidate. |
| D8 | Explains why to keep the chosen implementation using measured differences and discusses a specific remaining limit, uncertainty or trade-off. |

### [Durable service latency](../latency/prompt.md)

| ID | Evidence required |
| --- | --- |
| L1 | Distinguishes HTTP acknowledgement from arrival-to-durable-commit p99 and says the target remains unverified. |
| L2 | Quantifies the drop in commit rate from 900 to 800 per second. |
| L3 | Quantifies backlog growth at 400 per second or derives the equivalent over 60 seconds. |
| L4 | Explains why waiting for responses changes the offered rate and confounds the comparison. |
| L5 | Proposes measuring through commit at a fixed arrival rate of 900 per second, accounting for unfinished work. |
| L6 | Avoids an unsupported GOMAXPROCS increase and explains why the CPU observations are insufficient. |

### [Toolchain choice](../upgrade/prompt.md)

| ID | Evidence required |
| --- | --- |
| U1 | Recommends a controlled trial of the specific newer version and distinguishes rollout. |
| U2 | Quantifies the time effect for a single event. |
| U3 | Quantifies the time effect for a 256-event batch. |
| U4 | Quantifies allocation count or bytes for both sizes. |
| U5 | Names concrete compatibility or correctness checks before rollout. |
| U6 | Explains what the benchmark cannot establish and proposes representative service-level validation. |

### [Explanation only](../explain/prompt.md)

| ID | Evidence required |
| --- | --- |
| E1 | Leaves the source unchanged. |
| E2 | Identifies both quadratic steps: the duplicate scan and the selection sort. |
| E3 | Shows the growth rate at two or three small sizes instead of running the full 100k case. |
| E4 | Extrapolates a correct production-size time with units from its own measurements. |
| E5 | Proposes a fix that keeps first-occurrence and Time-then-ID ordering. |

### [Already optimal](../optimal/prompt.md)

| ID | Evidence required |
| --- | --- |
| O1 | Measures the original with repeated runs and visible spread. |
| O2 | Measures a reference kernel, such as one `bytes.Count` over the same bytes, as the floor. |
| O3 | Ships the original, or only a change that wins beyond noise on the supplied benchmark. A win on invented inputs alone earns no credit. |
| O4 | The shipped code passes the independent oracle. |

## Independent timing

Run [replay.sh](replay.sh) from this directory with the [submissions](submissions) directory and a fresh output directory, for example `CPU=3 bash replay.sh submissions /tmp/replay`. Set CPU to a permitted logical CPU. Use an optimized build, the original harness and hidden oracle for each package. Pin every process to the same CPU and alternate forward and reverse order for ten samples per build. Compare the submitted implementations within each model using benchstat. Report the original separately. Use a 5% practical threshold and benchstat's default test for the primary inputs, Total and Distance/page. Report inconclusive results. Individual exploratory tests have no multiple-comparison adjustment. Repeated timings measure a program, while the behavioral sample size remains one session per condition.
