#!/usr/bin/env bash
# Usage from evals/comparison: bash replay.sh submissions /path/to/fresh-output
# Submissions are grouped by model-condition/task. "with" used the first skill
# release, "v2" the current SKILL.md, "without" no skill.
set -euo pipefail
src=$(realpath "${1:?pass the submissions directory}")
mkdir "${2:?pass a fresh output directory}"
out=$(realpath "$2")
tmp=$(mktemp -d)
trap 'rm -r -- "$tmp"' EXIT
export GOMAXPROCS=1
versions=(original astra-with luna-without sol-with luna-v2 sol-without luna-with astra-v2 astra-without sol-v2)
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
    for f in "$code/"*.go; do
      if [[ $f != *_test.go ]]; then cp "$f" "$d/"; fi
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
    for model in astra sol luna; do
      benchstat "$model-without.txt" "$model-with.txt" > "$model.stat"
      benchstat "$model-without.txt" "$model-v2.txt" > "$model-v2.stat"
      benchstat "$model-with.txt" "$model-v2.txt" > "$model-v1-v2.stat"
    done
    benchstat original.txt *-with.txt *-without.txt *-v2.txt > all.stat
  )
done
