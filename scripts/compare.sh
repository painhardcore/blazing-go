#!/bin/sh
# Run from the package directory so relative fixture paths resolve identically.
set -eu
if [ "$#" -lt 3 ] || [ "$#" -gt 4 ]; then
    echo "usage: $0 OLD_BINARY NEW_BINARY BENCH_REGEX [BENCHTIME]" >&2
    exit 2
fi
out=$(mktemp -d)
echo "Samples in $out"
run_sample() {
    "$1" -test.run='^$' -test.bench="$pattern" -test.benchtime="$duration" \
        -test.benchmem > "$out/sample.txt" || {
        cat "$out/sample.txt" >&2
        exit 1
    }
    awk '/^Benchmark[^[:space:]]*[[:space:]]+[0-9]+[[:space:]]/ {print $1}' \
        "$out/sample.txt" > "$out/names"
    if [ ! -s "$out/names" ]; then
        echo "No benchmark results from $1 for $pattern" >&2
        cat "$out/sample.txt" >&2
        exit 1
    fi
    sort "$out/names" > "$out/current"
    if [ -f "$out/expected" ]; then
        diff -u "$out/expected" "$out/current" || exit 1
    else
        cp "$out/current" "$out/expected"
    fi
    cat "$out/sample.txt" >> "$out/$2.txt"
}
pattern=$3
duration=${4:-1s}
for round in 1 2 3 4 5; do
    run_sample "$1" old
    run_sample "$2" new
    run_sample "$2" new
    run_sample "$1" old
done
if command -v benchstat >/dev/null 2>&1; then
    benchstat "$out/old.txt" "$out/new.txt"
else
    echo "benchstat unavailable. Summarize old.txt and new.txt per benchmark." >&2
fi
