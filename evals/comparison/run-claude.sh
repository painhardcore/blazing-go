#!/usr/bin/env bash
# Usage: bash run-claude.sh MODEL TASK skill|control [OUT]
# Runs one fresh Claude Code session. "skill" installs a frozen copy of this
# skill and starts the prompt with /blazing-go; "control" installs nothing.
# Tasks: records distance latency upgrade explain optimal.
# Put the real go binary first on PATH: a version-manager shim adds latency to every call.
set -euo pipefail
model=${1:?pass a model, such as claude-haiku-5-5}
task=${2:?pass a task directory name under evals}
condition=${3:?pass skill or control}
root=$(cd "$(dirname "$0")/../.." && pwd)
E=$root/evals
w=$(realpath -m "${4:-runs}/$model-$condition/$task")
cfg=$w/config

rm -rf "$w"
mkdir -p "$w/work" "$cfg"
ln -s "${CLAUDE_CREDENTIALS:-$HOME/.claude/.credentials.json}" "$cfg/.credentials.json"
prompt=$(cat "$E/$task/prompt.md")
case $condition in
  skill)
    mkdir -p "$cfg/skills/blazing-go"
    cp -R "$root"/{SKILL.md,agents,references,scripts} "$cfg/skills/blazing-go/"
    prompt="/blazing-go $prompt" ;;
  control) ;;
  *) echo "condition must be skill or control" >&2; exit 2 ;;
esac
case $task in
  latency) ;;
  upgrade)
    cp "$E/upgrade/go.mod" "$E/upgrade/decode_test.go" "$w/work/"
    prompt+=$'\n\nToolchains: go1.26.12 (current) and go1.27.5. Benchmark (unchanged package, same flags and machine):\n\n```\n'"$(cat "$E/comparison/versions.txt")"$'\n```' ;;
  *) cp -R "$E/$task/fixture/." "$w/work/" ;;
esac
(cd "$w/work" && git init -q && git add -A && git -c user.name=eval -c user.email=eval@localhost commit -qm original --allow-empty)
printf '%s\n' "$prompt" > "$w/prompt.txt"

start=$(date +%s)
cd "$w/work"
status=0
# Non-interactive sessions cannot ask for approval, so the allowlist decides what runs.
# Claude Code still refuses commands it cannot check statically, such as `taskset ./x.test`.
env -u CLAUDECODE -u CLAUDE_CODE_SESSION_ID -u CLAUDE_CODE_CHILD_SESSION -u CLAUDE_CODE_ENTRYPOINT \
  CLAUDE_CONFIG_DIR="$cfg" GOTOOLCHAIN=local timeout 2400 \
  claude -p --model "$model" --effort medium --add-dir /tmp --permission-mode acceptEdits \
  --allowedTools Read Edit Write Glob Grep Skill \
    'Bash(go:*)' 'Bash(benchstat:*)' 'Bash(taskset:*)' 'Bash(GOMAXPROCS=*)' 'Bash(perf stat:*)' \
    'Bash(ls:*)' 'Bash(cat:*)' 'Bash(head:*)' 'Bash(tail:*)' 'Bash(wc:*)' 'Bash(diff:*)' 'Bash(mkdir:*)' 'Bash(cp:*)' \
    'Bash(tee:*)' 'Bash(sort:*)' 'Bash(uniq:*)' 'Bash(cut:*)' 'Bash(cd:*)' 'Bash(echo:*)' 'Bash(printf:*)' 'Bash(set:*)' \
    'Bash(sed:*)' 'Bash(find:*)' 'Bash(gofmt:*)' 'Bash(for:*)' 'Bash(test:*)' 'Bash(true)' 'Bash(sleep:*)' 'Bash(time:*)' 'Bash(env:*)' \
    'Bash(/tmp/*)' 'Bash(./*)' 'Bash(objdump:*)' 'Bash(grep:*)' 'Bash(git show:*)' 'Bash(git log:*)' 'Bash(git ls-files:*)' 'Bash(git checkout:*)' 'Bash(git add:*)' \
    'Bash(mktemp:*)' 'Bash(nproc)' 'Bash(lscpu:*)' 'Bash(git diff:*)' 'Bash(git status:*)' 'Bash(git stash:*)' 'Bash(rg:*)' 'Bash(awk:*)' \
    'Bash(sh:*)' 'Bash(d=*)' \
  --output-format stream-json --verbose "$prompt" < /dev/null > "$w/transcript.jsonl" 2> "$w/stderr.txt" || status=$?
echo $(( $(date +%s) - start )) > "$w/seconds"
jq -r 'select(.type=="result") | .result' "$w/transcript.jsonl" > "$w/answer.md"
git add -A && git diff --cached HEAD > "$w/diff.patch"
# A session that hit a usage limit ends within seconds at zero cost: rerun it.
meta=$(jq -r 'select(.type=="result") | "cost=\(.total_cost_usd) turns=\(.num_turns) denials=\(.permission_denials|length)"' "$w/transcript.jsonl")
echo "$model $condition $task exit=$status seconds=$(cat "$w/seconds") $meta"
