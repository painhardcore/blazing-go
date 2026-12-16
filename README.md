# Blazing Go

A Go performance skill for Claude Code, Codex and other agents that support Agent Skills.

Blazing Go measures before it edits. The agent saves a baseline of the original code, profiles it and measures a reference kernel as the practical floor. Then it tries a first candidate and a competing one. It keeps pushing until it meets your target or reaches the floor. It stops at behavior, safety, security and scope limits, and it reports the gain it left on the table. Questions such as "why is this slow?" get measurements and a diagnosis, with no edits.

## Results

Three GPT models took the same four tasks with the current skill, with the first release and without a skill. The [27 checks](evals/comparison/protocol.md) cover measurement, correctness, alternatives, service latency and upgrade advice.

![Checks passed with and without Blazing Go. Astra 27 and 25, Sol 27 and 24, Luna 25 and 9 out of 27.](.github/results.svg)

| Model at medium effort | Current skill | First release | No skill |
| --- | ---: | ---: | ---: |
| GPT-6.3 Astra | **27/27** | 27/27 | 25/27 |
| GPT-6.2 Sol | **27/27** | 24/27 | 24/27 |
| GPT-6 Luna | **25/27** | 22/27 | 9/27 |

A higher score means the agent showed more of the requested evidence: a measured baseline, a competing implementation, the gap to a measured floor and numbers behind each claim. On its own, a score says little about which program runs faster, so every submission was also rebuilt and timed.

### How fast was the code?

Median time per operation from the first of two replays. Lower is better. Each build ran ten times per replay on one pinned CPU, one process at a time. The original code took about 500 µs to count records in 1 MiB and about 8,100 ns to compare two 4 KiB fingerprints.

| Model | Records, current skill | Records, no skill | Fingerprints, current skill | Fingerprints, first release | Fingerprints, no skill |
| --- | ---: | ---: | ---: | ---: | ---: |
| GPT-6.3 Astra | 26.00 µs | 25.34 µs | 421 ns | 607 ns | 507 ns |
| GPT-6.2 Sol | 24.40 µs | 25.28 µs | 489 ns | 677 ns | 492 ns |
| GPT-6 Luna | 25.24 µs | 24.90 µs | 714 ns | 753 ns | 765 ns |

With the first release, Astra and Sol wrote fingerprint code that took 19% and 44% longer than the same model without a skill. With the current skill, no model's code lost to its no-skill version in either replay, and Astra's and Sol's code took 19% to 31% less time than their first-release code. Single wins over the no-skill code did not repeat: Astra was 17% faster in the first replay and Luna 24% faster in the second, each inconclusive in the other. Record counting is within noise for every model. All submissions passed independent correctness tests. On 13-byte inputs, Luna's current-skill code took 29% and 32% longer than its no-skill version in the two replays.

These are single sessions on one virtual Linux amd64 host, on tasks used during development. See the [current-skill rerun](evals/comparison/v2.md), the [first comparison](evals/comparison/results.md), the [individual checks](evals/comparison/scores.tsv) and the [timing samples](evals/comparison/timings-v2.tsv).

## Install

With the [skills CLI](https://github.com/vercel-labs/skills#readme):

```sh
# Claude Code
npx skills add painhardcore/blazing-go --skill blazing-go -a claude-code

# Codex
npx skills add painhardcore/blazing-go --skill blazing-go -a codex
```

Add `-g` to install for all your projects. To install from a local checkout, replace `painhardcore/blazing-go` with its absolute path.

Without Node.js, copy the runtime files from a checkout:

| Agent | All your projects | One project |
| --- | --- | --- |
| Claude Code | `~/.claude/skills/blazing-go` | `<project>/.claude/skills/blazing-go` |
| Codex | `~/.agents/skills/blazing-go` | `<project>/.agents/skills/blazing-go` |

```sh
git clone https://github.com/painhardcore/blazing-go.git
cd blazing-go
skill_dir="$HOME/.claude/skills/blazing-go"   # or another path from the table
mkdir -p "$skill_dir"
cp -R SKILL.md LICENSE agents references scripts "$skill_dir/"
```

## Use

Start a new agent session after installation. Invoke the skill directly. Agents also load it on their own for Go performance questions, but not reliably.

Claude Code:

```text
/blazing-go Optimize our importer. Keep the Go 1.24 API and memory budget. Show the measured trade-offs on typical and tiny inputs.
```

Codex:

```text
$blazing-go Optimize our importer. Keep the Go 1.24 API and memory budget. Show the measured trade-offs on typical and tiny inputs.
```

Give it representative inputs, a target metric and any deployment constraints. It uses your project's Go toolchain. `benchstat` is optional. Without it the agent reports sample counts, medians and ranges.

## Steer it from the prompt

| Default | To change it, say |
| --- | --- |
| `unsafe`, assembly and `GOEXPERIMENT` code are kept only when they beat the best safe version beyond noise, with a portable fallback and tests | "Safe, portable Go only." |
| Library code gets no new goroutines, global state or process-wide settings (GOMAXPROCS, GOGC, GOMEMLIMIT); the measured gain is reported | "This is a service that owns its process; tune it." |
| No new dependencies, toolchain upgrades, PGO or build flags | "You may add modules." or "You may try Go 1.27 and PGO." |
| Validation and hash-flooding resistance stay intact | Not adjustable. |
| Pushes toward the measured floor, even if the code grows | "Stop at 2x." or "Target: under 50 µs per MiB." or "Keep the code simple." |
| "Why is X slow?" gets measurements and a diagnosis, with no edits | "Explain, then fix it." |

The [benchmarking guide](references/benchmarking.md) covers reproducible comparisons. The [diagnostics guide](references/diagnostics.md) helps choose a profile or trace, [Go techniques](references/techniques.md) helps select changes and the [hardware guide](references/hardware.md) estimates the remaining headroom. The agent reads the sections relevant to the workload.

## Optional second pass

For a review after the first answer, ask for one check at a time with the [review guide](references/review.md):

- **For a service or toolchain decision**, ask "Use $blazing-go and follow 'Check the numbers' in references/review.md. Use only these observations." Include the original measurements.
- **For a code change**, ask "Use $blazing-go and follow 'Run one experiment' in references/review.md for this package. Keep my code intact and show the saved comparison report."

In a [follow-up on a first-release Luna answer](evals/comparison/luna.md), checking the numbers added two verified observations, raising that answer's evidence from 22 to 24 of 27. The extra review takes another turn.

## Run the evaluations

The tasks, prompts, fixtures and hidden oracles are in [evals](evals). The [protocol](evals/comparison/protocol.md) defines every check. To repeat the GPT comparison:

```sh
cd evals/comparison
bash run-codex.sh gpt-6-luna records runs   # one fresh session per model and task
CPU=3 bash replay.sh submissions /tmp/blazing-go-replay   # rebuild and time every submission
```

`run-codex.sh` gives each session a frozen copy of the skill and nothing else from your setup. `replay.sh` needs `benchstat` and `taskset`.

## License

[MIT](LICENSE)
