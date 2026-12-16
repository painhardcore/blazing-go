#!/usr/bin/env bash
# Usage from evals: bash replay.sh distance /path/to/candidates
# Each candidate is a subdirectory containing its implementation.
set -euo pipefail
case "${1:-}" in
  distance) name=Distance; primary=page; ps=1; cpus=${CPU:-0} ;;
  encode) name=Encode; primary=batch; ps=1; cpus=${CPU:-0} ;;
  counters) name=Shared; primary=mixed; ps=4; cpus=${CPUS:-0-3} ;;
  *) echo "Specify distance, encode or counters and a candidate directory" >&2; exit 2 ;;
esac
task=$1
src=$2
out=$(mktemp -d)
echo "Results in $out"
go version > "$out/environment.txt"
go env GOOS GOARCH GOAMD64 CGO_ENABLED GOEXPERIMENT GOFLAGS >> "$out/environment.txt"
versions=()
for dir in "$task/fixture" "$src"/*; do
  v=$(basename "$dir")
  mkdir "$out/$v"
  cp "$task"/fixture/{go.mod,*_test.go} "$task"/check/oracle_test.go "$dir/$task.go" "$out/$v/"
  (
    cd "$out/$v" || exit 1
    go test -count=1 -timeout=30s . || exit 1
    go vet . || exit 1
    if [[ $task == counters ]]; then
      GOMAXPROCS=4 go test -race -count=1 -timeout=60s . || exit 1
    fi
    go test -c -o "$out/$v.test" .
  ) > "$out/$v-checks.log" 2>&1 || { cat "$out/$v-checks.log" >&2; exit 1; }
  versions+=("$v")
done
cd "$out"
measure() {
  local v=$1
  GOMAXPROCS=$ps taskset -c "$cpus" "./$v.test" -test.run='^$' \
    -test.bench="^Benchmark$name$/^$primary$" -test.benchmem -test.benchtime=120ms >> "$v.txt"
  if (( round < 6 )); then
    if [[ $task == encode ]]; then
      GOMAXPROCS=1 taskset -c "$cpus" "./$v.test" -test.run='^$' \
        -test.bench='^BenchmarkEncode$/^(single|short)$' -test.benchmem -test.benchtime=80ms >> "$v.txt"
    elif [[ $task == distance ]]; then
      GOMAXPROCS=1 taskset -c "$cpus" "./$v.test" -test.run='^$' \
        -test.bench='^BenchmarkDistance$/^(tiny|uneven|stream)$' -test.benchmem -test.benchtime=60ms >> "$v.txt"
    else
      GOMAXPROCS=4 taskset -c "$cpus" "./$v.test" -test.run='^$' \
        -test.bench='^BenchmarkShared$/^(tiny|hot)$' -test.benchmem -test.benchtime=80ms >> "$v.txt"
      GOMAXPROCS=1 taskset -c "${CPU:-0}" "./$v.test" -test.run='^$' \
        -test.bench='^BenchmarkShared$/^mixed$' -test.benchmem -test.benchtime=80ms >> "$v.txt"
    fi
  fi
}
for ((round=0; round<10; round++)); do
  for ((j=0; j<${#versions[@]}; j++)); do
    i=$(( round % 2 == 0 ? j : ${#versions[@]} - 1 - j ))
    measure "${versions[i]}"
  done
done
# benchstat treats results with the same benchmark name as one group.
for v in "${versions[@]}"; do
  suffix=''
  if [[ $ps != 1 ]]; then suffix="-$ps"; fi
  awk -v key="Benchmark$name/$primary$suffix" '$1 == key {n++} END {exit n != 10}' "$v.txt" || {
    echo "Expected 10 primary samples in $v.txt" >&2
    exit 1
  }
  if [[ $v != fixture ]]; then
    benchstat fixture.txt "$v.txt" > "$v-summary.txt"
  fi
done
for control in *-plain.txt; do
  [[ -f $control ]] || continue
  prefix=${control%-plain.txt}
  if [[ -f $prefix-skill.txt ]]; then
    benchstat "$control" "$prefix-skill.txt" > "$prefix-paired.txt"
  fi
  if [[ -f $prefix-revised.txt ]]; then
    benchstat "$control" "$prefix-revised.txt" > "$prefix-revised-paired.txt"
  fi
done
