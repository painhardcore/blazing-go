# Current skill against fresh controls

This page compares the current SKILL.md with fresh no-skill controls on three GPT models and three Claude models. Both conditions used the same setup. With the skill, every model passed more checks. Claude's code also ran faster on the main fingerprint case for all three models. GPT's code did not: two GPT controls wrote AVX2 assembly for record counting and beat the skill's version by about 30%.

## Setup

Each model ran six tasks at medium effort. Every task ran in its own fresh session, one session at a time on the same host. In the skill condition, the session got a frozen copy of the skill and the prompt began with `$blazing-go` (Codex) or `/blazing-go` (Claude Code). In the control condition, the session got no skill and the same prompt without the prefix. No session saw any other skills or instructions.

- **GPT:** [run-codex.sh](run-codex.sh) with `codex exec`, a workspace-write sandbox and approvals off. The skill sessions are the rerun described in [v2.md](v2.md). The controls are new.
- **Claude:** [run-claude.sh](run-claude.sh) with `claude -p`, accept-edits mode and a fixed command allowlist. Claude Code refused 0–12 commands per session that it could not check statically, such as `taskset ./x.test`, shell variables and `rm`. That works against the skill condition, because the skill asks for pinned runs. The models fell back to unpinned interleaved runs. Five Opus controls hit a usage limit and were rerun after it reset.

## Checks passed

The [rubric](protocol.md) has 27 core checks over four tasks, plus 9 checks over the two newer tasks. See the [core scores](scores.tsv), the [newer-task scores](scores-newer.tsv) and the [answers](answers).

| Model | Records /7 | Fingerprints /8 | Latency /6 | Toolchain /6 | **Core /27** | Explain /5 | Optimal /4 | **All /36** |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| GPT-6.3 Astra | 7 / 7 | 8 / 7 | 6 / 6 | 6 / 6 | **27 / 26** | 5 / 4 | 4 / 2 | **36 / 32** |
| GPT-6.2 Sol | 7 / 7 | 8 / 7 | 6 / 4 | 6 / 6 | **27 / 24** | 4 / 3 | 4 / 3 | **35 / 30** |
| GPT-6 Luna | 7 / 4 | 8 / 5 | 5 / 3 | 5 / 2 | **25 / 14** | 3 / 2 | 4 / 1 | **32 / 17** |
| Claude Haiku 5.5 | 7 / 5 | 8 / 7 | 6 / 5 | 6 / 6 | **27 / 23** | 5 / 3 | 4 / 3 | **36 / 29** |
| Claude Sonnet 5.5 | 7 / 3 | 6 / 4 | 6 / 5 | 6 / 6 | **25 / 18** | 4 / 3 | 4 / 3 | **33 / 24** |
| Claude Opus 5.5 | 7 / 6 | 8 / 8 | 6 / 6 | 6 / 6 | **27 / 26** | 5 / 5 | 4 / 3 | **36 / 34** |

Each cell gives **skill / control**. Over all 36 checks, GPT passed 103 of 108 with the skill and 79 without. Claude passed 105 with the skill and 87 without.

- **Correctness.** Every submission passed the independent oracle and kept the supplied benchmarks. No session edited code on a read-only task.
- **Baselines.** One skill session and two controls changed code before timing the original. Claude Sonnet with the skill compiled the original fingerprint code but timed it only after the rewrite (D1). Claude Sonnet's control rewrote the record counter first, and GPT Luna's control changed the already-optimal code without running any benchmark.
- **What the controls skipped.** No control measured a reference floor on the already-optimal task (O2). Haiku, Sonnet and Luna answered the explanation task from the code alone. Sonnet's and Luna's controls measured no competing implementation. Luna's toolchain answer gave no numbers.
- **Already optimal.** Every skill session kept the original. Among the controls, Astra and Luna shipped changes that independent timing found within noise of the original. Sol shipped an AVX2 loop that took 18% less time on the supplied benchmark (p<.001), which earns O3.

## Independent timings

[replay.sh](replay.sh) rebuilt every submission with the original harness and the independent oracle, then timed it twice in separate replays (`CPU=3 bash replay.sh` and `MODELS=claude CPU=3 bash replay.sh`). One process ran at a time on CPU 3 with GOMAXPROCS=1, ten 100 ms samples per build in alternating order. Go 1.27.1, Linux amd64, GOAMD64=v1, AMD EPYC 7543. A difference counts only if it exceeds 5% and passes benchstat's default test in both replays. See the samples summarized by case for [GPT](timings-gpt.tsv) ([second replay](timings-gpt-confirm.tsv)) and [Claude](timings-claude.tsv) ([second replay](timings-claude-confirm.tsv)).

Medians are from the first replay. The change columns give the skill's time against its control in each replay.

| Primary case | Skill | Control | Replay 1 | Replay 2 |
| --- | ---: | ---: | --- | --- |
| Astra, records | 25.59 µs | 18.47 µs | **39% more** | **26% more** |
| Sol, records | 25.41 µs | 19.29 µs | **32% more** | **32% more** |
| Luna, records | 25.33 µs | 25.64 µs | Inconclusive | Inconclusive |
| Haiku, records | 26.87 µs | 26.96 µs | Inconclusive | Inconclusive |
| Sonnet, records | 26.74 µs | 27.25 µs | Inconclusive | Inconclusive |
| Opus, records | 27.06 µs | 26.84 µs | Inconclusive | Inconclusive |
| Astra, 4 KiB | 432 ns | 459 ns | Inconclusive | Inconclusive |
| Sol, 4 KiB | 440 ns | 357 ns | **23% more** | **28% more** |
| Luna, 4 KiB | 616 ns | 641 ns | Inconclusive | Inconclusive |
| Haiku, 4 KiB | 549 ns | 636 ns | **14% less** | **22% less** |
| Sonnet, 4 KiB | 636 ns | 766 ns | **17% less** | **14% less** |
| Opus, 4 KiB | 471 ns | 514 ns | **8% less** | **10% less** |

The original took about 500 µs to count records in 1 MiB and about 8,000 ns to compare two 4 KiB fingerprints. Every submission allocated nothing on any case.

- **Records.** Every skill version and the remaining controls use `bytes.Count`, and they tie at about 25 µs. The Astra and Sol controls added an AVX2 assembly loop for large blocks, with a `bytes.Count` fallback for small blocks and other CPUs.
- **Fingerprints.** All three Claude skill versions beat their controls on 4 KiB in both replays. Sol's control beat its skill version. Astra and Luna were inconclusive.
- **Other cases that held in both replays.** Claude Haiku's skill version took 21% and 18% less time on tiny inputs and 9% less on 32 MiB streams. Sonnet's took 11% and 15% less on streams. Opus's took 9% and 7% less on uneven inputs. GPT Luna's skill version took 61% and 65% less time on uneven inputs, and Sol's 27% and 29% less on tiny inputs. Against that, Astra's skill version took 84% more time on tiny inputs, Luna's 53% and 57% more, and Sol's 14% more on streams.
- A third Claude replay with the committed script gave the same direction on every primary case.

## What this suggests

The skill reliably adds the measurement, the alternatives and the honest reporting the rubric asks for, on both model families. It does not reliably produce faster code. The skill tells the agent to measure a reference kernel such as `bytes.Count` as the practical floor. On records, every skill session reached that floor and stopped. Two GPT controls did not treat `bytes.Count` as a floor and beat it. The skill permits assembly that wins beyond noise, but no skill session measured any. Claude Opus and Sonnet expected no gain over `bytes.Count`, and Claude Haiku read "standard library only" as excluding assembly.

The skill has since changed. It treats the standard-library kernel as a reference rather than the floor, defaults to safe Go, and asks for a measured low-level candidate when the caller wants maximum speed. In spot checks on the record counter with the revised skill, GPT Sol wrote and measured an AVX2 kernel but did not ship it because a repeat comparison could not separate it from `bytes.Count`. Claude Haiku shipped one that took 29% less time than its earlier submission in independent timing and passed the oracle. Claude Sonnet still declined without measuring. On the already-optimal task, both Sol and Sonnet kept the original. The tables above were not rerun.

## Limits

This is one session per model, task and condition, on tasks used during development. The grader knew the condition. The two families ran under different harnesses and permission rules. Timings come from one virtual host. Treat the differences as observations from single sessions, not as effect sizes.
