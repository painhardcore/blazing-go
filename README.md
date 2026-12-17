# Blazing Go

A Go performance skill for Claude Code, Codex and other agents that support Agent Skills.

Blazing Go measures before it edits. The agent saves a baseline of the original code, profiles it, measures a standard-library reference kernel to beat and estimates the hardware floor. Then it tries a first candidate and a competing one. It keeps pushing until it meets your target or reaches the floor. By default it writes safe, portable Go. Assembly and `unsafe` code are on the table only when you ask for maximum speed. It stops at behavior, safety, security and scope limits, and it reports the gain it left on the table. Questions such as "why is this slow?" get measurements and a diagnosis, with no edits.

## Results

Three GPT models and three Claude models took six tasks, once with the current skill and once with no skill. Every task ran in its own fresh session under the same setup in both conditions. The [27 core checks](evals/comparison/protocol.md) cover measurement, correctness, alternatives, service latency and upgrade advice. Nine more cover an explanation-only task and code that is already near its limit.

![Checks passed with and without Blazing Go, out of 27. GPT-6.3 Astra 27 and 26, GPT-6.2 Sol 27 and 24, GPT-6 Luna 25 and 14, Claude Haiku 5.5 27 and 23, Claude Sonnet 5.5 25 and 18, Claude Opus 5.5 27 and 26.](.github/results.svg)

| Model at medium effort | Core, skill | Core, no skill | All 36, skill | All 36, no skill |
| --- | ---: | ---: | ---: | ---: |
| GPT-6.3 Astra | **27/27** | 26/27 | **36/36** | 32/36 |
| GPT-6.2 Sol | **27/27** | 24/27 | **35/36** | 30/36 |
| GPT-6 Luna | **25/27** | 14/27 | **32/36** | 17/36 |
| Claude Haiku 5.5 | **27/27** | 23/27 | **36/36** | 29/36 |
| Claude Sonnet 5.5 | **25/27** | 18/27 | **33/36** | 24/36 |
| Claude Opus 5.5 | **27/27** | 26/27 | **36/36** | 34/36 |

A higher score means the agent showed more of the requested evidence: a measured baseline, a competing implementation, the gap to a measured floor and numbers behind each claim. The skill helped most where the model skipped those steps on its own, such as Luna and Sonnet. On its own, a score says little about which program runs faster, so every submission was also rebuilt and timed.

### How fast was the code?

Median time per operation from the first of two replays. Lower is better. Each build ran ten times per replay on one pinned CPU, one process at a time. The original code took about 500 µs to count records in 1 MiB and about 8,000 ns to compare two 4 KiB fingerprints.

| Model | Records, skill | Records, no skill | Fingerprints, skill | Fingerprints, no skill |
| --- | ---: | ---: | ---: | ---: |
| GPT-6.3 Astra | 25.59 µs | **18.47 µs** | 432 ns | 459 ns |
| GPT-6.2 Sol | 25.41 µs | **19.29 µs** | 440 ns | **357 ns** |
| GPT-6 Luna | 25.33 µs | 25.64 µs | 616 ns | 641 ns |
| Claude Haiku 5.5 | 26.87 µs | 26.96 µs | **549 ns** | 636 ns |
| Claude Sonnet 5.5 | 26.74 µs | 27.25 µs | **636 ns** | 766 ns |
| Claude Opus 5.5 | 27.06 µs | 26.84 µs | **471 ns** | 514 ns |

Bold marks a difference above 5% that held in both replays. All submissions passed independent correctness tests.

- **Claude.** All three skill versions compared fingerprints 8% to 22% faster than their no-skill versions in both replays. Record counting tied.
- **GPT.** The skill did not make the code faster. The Astra and Sol controls wrote an AVX2 assembly loop for record counting and beat the skill versions by 26% to 39%. Every skill session stopped at the standard library's `bytes.Count`, which that version of the skill treated as the practical floor. The skill now treats it as a reference to beat and, when you ask for maximum speed, has the agent measure an assembly candidate. Sol's control also compared fingerprints faster. Luna's skill version was 61% to 65% faster on uneven inputs.

The skill reliably adds the measurement and reporting. It does not guarantee faster code. These are single sessions on one virtual Linux amd64 host, on tasks used during development. See the [comparison with fresh controls](evals/comparison/controls.md), the [individual checks](evals/comparison/scores.tsv) and the timing samples for [GPT](evals/comparison/timings-gpt.tsv) and [Claude](evals/comparison/timings-claude.tsv). Earlier GPT runs compared the [first release](evals/comparison/results.md) and [the current skill](evals/comparison/v2.md) with the first study's controls.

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
| Safe, portable Go. `unsafe`, assembly and `GOEXPERIMENT` code are written only when you ask for maximum speed, and kept only when they beat the best safe version beyond noise, with a portable fallback and tests | "As fast as you can; assembly is fine." or "Safe, portable Go only." |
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

The tasks, prompts, fixtures and hidden oracles are in [evals](evals). The [protocol](evals/comparison/protocol.md) defines every check. To repeat the comparison:

```sh
cd evals/comparison
bash run-codex.sh gpt-6-luna records skill runs           # or control; one fresh Codex session
bash run-claude.sh claude-haiku-5-5 records skill runs    # or control; one fresh Claude Code session
CPU=3 bash replay.sh submissions /tmp/blazing-go-replay   # rebuild and time the GPT submissions
MODELS=claude CPU=3 bash replay.sh submissions /tmp/blazing-go-replay-claude
```

In the `skill` condition, each session gets a frozen copy of the skill and nothing else from your setup. In the `control` condition, it gets nothing. `run-claude.sh` needs `jq`. `replay.sh` needs `benchstat` and `taskset`.

## License

[MIT](LICENSE)
