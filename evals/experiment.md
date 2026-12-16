# Controlled optimization trials

Use the supplied prompts unchanged. A generation means one fresh session. Give controls no skill, assisted sessions the skill and references. Only provide the fixture, prompt and local toolchain. Never reveal the oracle, other attempts or evaluation criteria. Retain the answer and original logs, and compare the actual source with the fixture. Avoid ranking models on a small sample.

## Design

For each workload, run two independent pairs per model at medium effort. Each pair has one control and one assisted generation. Counterbalance order and CPU assignment. Use the same time guidance for all generations. Freeze the skill during a workload. Use Distance for development, then evaluate changes on Counters without tuning against those results. Any revision prompted by Counters needs a new check and must be reported separately.

## Outcomes in priority order

1. Correctness is required. Check the original workload and API, ownership, portability, the hidden oracle and, for concurrency, the race detector. Preserve failures in the report. An invalid optimization does not count as a win.
2. Compare the submitted code on the same host with the original harness and interleaved timing runs. Use ten samples per implementation per primary case. Report the primary metric for every generation. Distance uses page ns/op at one P. Counters uses the shared mixed workload at four Ps. Also compare small, adverse and scaling cases. Use a 5% practical threshold and benchstat's default test for individual comparisons. Flag regressions under the same rule. These exploratory comparisons do not establish a population effect.
3. Score the evidence separately. Record each observable check as yes or no. Require saved measurements or a concrete result in the answer, not intent.
   - A measured original baseline before implementation changes.
   - Repeated original and final measurements with spread and allocations.
   - Evidence explaining the cost from a profile, generated code, counters or an isolating comparison.
   - A measured follow-up after the first candidate that supports stopping or revising it.
   - A correctness check beyond the visible tests, relevant to the specific risk.
   - A measured cost or trade-off outside the primary input or concurrency level.

Use the generation as the unit for behavioral comparisons. Benchmark repetitions estimate timing uncertainty for one implementation. They do not increase the number of generations. Report ties, failures, negative results and environmental limits. Stop after the held-out comparison if the observed weakness is resolved or the study cannot distinguish the effect. Do not iterate on a holdout until it wins.

## Follow-up on a fresh task

After the first two tasks, test whether a shorter workflow that asks for a competing approach up front changes Luna's tendency to stop after one candidate. Freeze it for two new pairs on Encode, one control first and one treatment first. The primary behavioral outcome is a measured follow-up comparing another implementation or a matched control. Also report batch time, single and short cases, allocated bytes and the independent oracle. Use the same timing and decision rules. This small, targeted experiment cannot establish the effect on other models.
