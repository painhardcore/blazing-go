# A second pass on one decision

Use only the requested section. Leave the first answer and its code intact. Report new evidence separately.

## Check the numbers

Use only the supplied observations. No commands. Show the arithmetic, with units.

- For queues, divide by each run's own duration. Compare arrival and completion rates before and after. Reconcile the change in pending work with the difference in counts. Keep acknowledgement and completion separate.
- For builds, put old and new **time, bytes and allocation count** side by side for each workload where available. Normalize time units. Flag trade-offs. Do not combine workloads without a known mix.

State what this changes in the decision. Identify any missing evidence. Leave implementation details out of this check.

## Run one experiment

For an authorized optimization, test one hypothesis against the current best in a scratch copy. Use the same input and build settings. Choose the most useful comparison.

- If most work is already in one library call, benchmark that primitive alone on the same volume of data. Quantify the gap and the work it skips.
- If a loop falls back to slower work, measure one alternative for the least improved input. Preserve the fast path for typical inputs. Check boundaries and portability.

Keep the caller's benchmark intact. Test equivalence and adverse inputs first. Save the variant source and name what changed. Never identify an old variant from timings alone.

Keep the shipped version unchanged. Recommend a switch only when the new code passes correctness checks, improves a relevant case beyond noise and stays within the caller's other budgets.

For two self-contained copies of a Go package, run this from the original package directory, where relative benchmark data resolves. Set `skill` to the skill directory and `candidate` to the scratch package. Both must be absolute paths. The helper tests and builds each package separately and invokes the standard comparison on the same fixtures, one binary at a time.

```sh
sh "$skill/scripts/compare-packages.sh" . "$candidate" '^BenchmarkName$' 100ms
```

Replace the selector with the actual benchmark name. Match the benchmark source, dependencies, effective toolchain, build flags and input files. Keep profiling separate. Run comparisons one at a time.

Link the saved report and raw samples. Use the report directly for medians, spread, allocation costs and sample count. Do not copy numbers from memory or convert percentages to speedup factors. If benchstat is unavailable, the raw samples remain available for analysis. Treat the decision as provisional until you can assess variability.

If runs disagree on the direction of a gain, keep the current version. Check whether the workload, test binary or hardware changed. State what is unresolved.
