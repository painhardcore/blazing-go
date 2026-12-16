#!/bin/sh
# Compare two self-contained copies of the same Go package.
set -eu
if [ "$#" -lt 3 ] || [ "$#" -gt 4 ]; then
    echo "usage: $0 OLD_DIR NEW_DIR BENCH_REGEX [BENCHTIME]" >&2
    exit 2
fi
helper=$(dirname "$0")/compare.sh
tmp=$(mktemp -d)
trap 'rm -r -- "$tmp"' EXIT
tmp=$(cd "$tmp" && pwd -P)
build() {
    go -C "$1" test -count=1 .
    go -C "$1" test -c -o "$tmp/$2.test" .
}
build "$1" old
build "$2" new
report=$(mktemp)
printf 'Comparison report: %s\n' "$report"
printf 'Old: %s\nNew: %s\nBenchmark: %s\n' "$1" "$2" "$3" > "$report"
sh "$helper" "$tmp/old.test" "$tmp/new.test" "$3" "${4:-100ms}" >> "$report" || {
    cat "$report" >&2
    exit 1
}
cat "$report"
