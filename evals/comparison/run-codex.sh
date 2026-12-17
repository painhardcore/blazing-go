#!/usr/bin/env bash
# Usage: bash run-codex.sh MODEL TASK skill|control [OUT]
# Runs one fresh Codex session. "skill" installs a frozen copy of this skill and
# starts the prompt with $blazing-go; "control" installs nothing.
# Tasks: records distance latency upgrade explain optimal.
# The session sees nothing else from your setup.
set -euo pipefail
model=${1:?pass a model, such as gpt-6-luna}
task=${2:?pass a task directory name under evals}
condition=${3:?pass skill or control}
root=$(cd "$(dirname "$0")/../.." && pwd)
E=$root/evals
w=$(realpath -m "${4:-runs}/$model-$condition/$task")
# Codex refuses to set up its helpers when CODEX_HOME is under the system temp directory.
C=${XDG_CACHE_HOME:-$HOME/.cache}/blazing-go-evals/$model-$condition-$task
auth=${CODEX_AUTH:-$HOME/.codex/auth.json}

rm -rf "$w" "$C"
mkdir -p "$w/work" "$w/home" "$w/go" "$C"
ln -s "$auth" "$C/auth.json"
# codex exec rejects every approval request, so approvals must be off; the sandbox still applies.
printf 'model_reasoning_effort = "medium"\napproval_policy = "never"\n' > "$C/config.toml"

prompt=$(cat "$E/$task/prompt.md")
case $condition in
  skill)
    mkdir -p "$w/home/.agents/skills/blazing-go"
    cp -R "$root"/{SKILL.md,agents,references,scripts} "$w/home/.agents/skills/blazing-go/"
    prompt="\$blazing-go $prompt" ;;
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
HOME="$w/home" CODEX_HOME="$C" GOCACHE="$w/go/cache" GOMODCACHE="$w/go/mod" GOTOOLCHAIN=local timeout 2400 \
  codex exec -m "$model" -s workspace-write --skip-git-repo-check --add-dir "$w/go" --add-dir /tmp \
  --json -o "$w/answer.md" "$prompt" < /dev/null > "$w/events.jsonl" 2> "$w/stderr.txt" || status=$?
echo $(( $(date +%s) - start )) > "$w/seconds"
git add -A && git diff --cached HEAD > "$w/diff.patch"
# The skill body appears in the saved session only when Codex injected it.
loaded=no
if grep -rqF 'Push within these lines' "$C/sessions" 2>/dev/null; then loaded=yes; fi
echo "$model $condition $task exit=$status seconds=$(cat "$w/seconds") skill=$loaded"
