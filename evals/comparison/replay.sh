#!/usr/bin/env bash
# Usage from evals/comparison: [MODELS=claude] bash replay.sh submissions /path/to/fresh-output
# Submissions are grouped by model-condition/task. "with" used the first skill
# release, "v2" the current SKILL.md. "without" used no skill in the first study's
# session layout; "control" used no skill in the same one-task-per-session layout
# as "v2". MODELS=claude times the Claude submissions instead of the GPT ones.
set -euo pipefail
src=$(realpath "${1:?pass the submissions directory}")
mkdir "${2:?pass a fresh output directory}"
out=$(realpath "$2")
tmp=$(mktemp -d)
trap 'rm -r -- "$tmp"' EXIT
export GOMAXPROCS=1
if [[ ${MODELS:-gpt} == claude ]]; then
  models=(haiku sonnet opus)
  versions=(original haiku-v2 sonnet-control opus-v2 haiku-control sonnet-v2 opus-control)
else
  models=(astra sol luna)
  versions=(original astra-with luna-control sol-v2 luna-without astra-control sol-with luna-v2 sol-without astra-v2 luna-with sol-control astra-without)
fi
{
  go version
  go env GOOS GOARCH GOAMD64 CGO_ENABLED GOEXPERIMENT GOFLAGS
  go version -m "$(command -v benchstat)"
  echo "CPU=${CPU:-3}"
} > "$out/environment.txt"
for task in records distance; do
  mkdir "$out/$task"
  for v in "${versions[@]}"; do
    d="$tmp/$task/$v"
    mkdir -p "$d"
    cp "../$task/fixture/go.mod" "../$task/fixture/${task}_test.go" "../$task/check/oracle_test.go" "$d/"
    code="$src/$v/$task"
    if [[ $v == original ]]; then code="../$task/fixture"; fi
    for f in "$code/"*.go "$code/"*.s; do
      if [[ -e $f && $f != *_test.go ]]; then cp "$f" "$d/"; fi
    done
    (
      cd "$d"
      go test -count=1 .
      go vet .
      if [[ -n ${MIN_GO:-} ]]; then
        GOTOOLCHAIN="$MIN_GO" go version
        GOTOOLCHAIN="$MIN_GO" go test -count=1 .
      fi
      go test -c -o "$d.test" .
      if [[ $task == distance && $v == luna-* ]]; then
        go tool objdump -s '^example.org/fingerprints[.]Distance$' "$d.test" > "$out/$task/$v.asm"
      fi
    ) > "$out/$task/$v.log" 2>&1 || { cat "$out/$task/$v.log" >&2; exit 1; }
  done
done
for task in records distance; do
  (
    cd "$out/$task"
    for ((round=0; round<10; round++)); do
      for ((i=0; i<${#versions[@]}; i++)); do
        if (( round % 2 )); then v=${versions[-1-i]}; else v=${versions[i]}; fi
        taskset -c "${CPU:-3}" "$tmp/$task/$v.test" -test.run='^$' \
          -test.bench='^Benchmark(Total|Distance)$' -test.benchtime=100ms -test.benchmem >> "$v.txt"
      done
    done
    for model in "${models[@]}"; do
      benchstat "$model-control.txt" "$model-v2.txt" > "$model-control.stat"
      if [[ -f $model-with.txt ]]; then
        benchstat "$model-without.txt" "$model-with.txt" > "$model.stat"
        benchstat "$model-without.txt" "$model-v2.txt" > "$model-v2.stat"
        benchstat "$model-with.txt" "$model-v2.txt" > "$model-v1-v2.stat"
      fi
    done
    benchstat "${versions[@]/%/.txt}" > all.stat
  )
done
