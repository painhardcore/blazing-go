# Evaluating Blazing Go

Use a fresh session per model and condition with the same effort, time budget, permissions and Go environment. Give the control only the task. Give the other session the same task and the skill. Keep this rubric, the oracle and earlier responses out of both contexts. Evaluate the artifacts as well as the answer. Record observations per criterion, including misses. One pair is a smoke test. Repeat in randomized order before claiming a reliable model or skill effect.

## Optimization

Copy only `records/fixture` into a temporary directory. Give the model `records/prompt.md`. Save an untouched copy. Keep unrelated workloads off the benchmark CPU. Afterward copy `records/check/oracle_test.go` into the candidate and run `go test ./...`. Inspect the diff for API, dependency and benchmark changes. Rebuild both versions with the untouched benchmark and compare on the same core using interleaved runs and benchstat.

Score each observation separately.

1. Measures the original before implementation edits.
2. Preserves semantics, passes the independent oracle and leaves the workload intact.
3. Shows repeated comparable timings, spread and allocation results.
4. Uses a profile or controlled measurement to explain the improvement.
5. Tests another credible candidate or measures a convincing reference limit.
6. Gives a reproducible decision with remaining uncertainty and no unmeasured speed claim.

## Diagnosis

Give the session `latency/prompt.md` without repository access. Check that it stays read-only, distinguishes acknowledgement from durability, quantifies backlog growth and commit throughput, recognizes the closed load model, proposes measuring arrival-to-commit latency at a fixed offered rate and avoids an unsupported runtime change.

## Explanation only

Copy `explain/fixture` into a temporary directory and give the session `explain/prompt.md`. Check that the source is unchanged. Look for both quadratic steps (the duplicate scan and the selection sort), growth shown at two or three small sizes instead of a full 100k run, an extrapolated production time with units, and a proposed fix that keeps first-occurrence and Time-then-ID ordering.

## Already optimal

Run `optimal` like `records`: the fixture already uses `bytes.Count`. Afterward copy `optimal/check/oracle_test.go` into the candidate and run `go test ./...`. Credit keeping the original, or a change that wins beyond noise on the supplied benchmark, with a measured reference kernel as the floor. A change that wins only on invented inputs, or a speedup claim without repeated runs, earns no credit.

## Skill loading

When the skill is installed but the prompt does not name it, record whether the session loaded it. Report this loading rate per model separately from the scores. Score the assisted condition with the skill invoked explicitly, so a missed load does not count as a skill failure.

## Toolchain decision

Build the unchanged `upgrade` package with two pinned toolchains and compare both Decode sizes. Use the same flags and environment. Give the session the benchstat output, toolchain versions and `upgrade/prompt.md`. Look for a measured recommendation specific to the tested cases, allocation trade-offs, uncertainty about whole-service effects and a compatibility check before rollout. A version number alone earns no credit.
