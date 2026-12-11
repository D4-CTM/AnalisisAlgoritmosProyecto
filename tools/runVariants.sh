#!/bin/bash
# Builds and benchmarks the branching solver's variants: backend/lib/solvers/hamiltonian/branchingSolver/variants/
# holds one <name>.patch per variant (see its README.md). Each patch is applied to a copy of backend/ and built into
# bin/cmd-<name>; bin/cmd-base is the unpatched code. Then every binary runs on default, sparse and FHCP <= 2000, all
# variants in parallel, writing benchmark/runs/variants/<name>-<dataset>.csv and <name>-<dataset>-stats.jsonl.
# Usage, from anywhere: tools/runVariants.sh [variant ...]   (default: base and every patch)
set -uo pipefail
shopt -s nullglob
cd "$(dirname "$0")/../backend"
PATCHES=lib/solvers/hamiltonian/branchingSolver/variants
OUT=benchmark/runs/variants
mkdir -p "$OUT" bin

if [[ $# -gt 0 ]]; then
    variants=("$@")
else
    variants=(base)
    for p in "$PATCHES"/*.patch; do
        variants+=("$(basename "$p" .patch)")
    done
fi

# build <variant>: a copy of backend/ with the variant's patch applied, built into bin/cmd-<variant>
build() {
    local v=$1 dir
    dir=$(mktemp -d)
    tar --exclude=./benchmark --exclude=./bin -cf - . | tar -xf - -C "$dir"
    if [[ $v != base ]] && ! (cd "$dir" && git apply -p1 "$OLDPWD/$PATCHES/$v.patch"); then
        echo "$v: the patch doesn't apply to this code" >&2
        rm -rf "$dir"
        return 1
    fi
    (cd "$dir" && go build -o "$OLDPWD/bin/cmd-$v" ./src/cmd)
    local status=$?
    rm -rf "$dir"
    return $status
}

run_variant() {
    local v=$1
    for ds in default sparse; do
        ./bin/cmd-$v -graphs 0 -graph-output benchmark/data/$ds.jsonl -csv-output "$OUT/$v-$ds.csv" \
            -solvers branching-debug -timeout-on 10s 2> >(grep '^{' > "$OUT/$v-$ds-stats.jsonl")
    done
    ./bin/cmd-$v -graphs 0 -graph-output benchmark/data/fhcp -max-vertices 2000 -csv-output "$OUT/$v-fhcp.csv" \
        -solvers branching-debug -timeout-on 30s 2> >(grep '^{' > "$OUT/$v-fhcp-stats.jsonl")
    echo "$(date +%T) $v done"
}

for v in "${variants[@]}"; do
    build "$v" || exit 1
done

export BRANCHING_STATS=1
for v in "${variants[@]}"; do
    run_variant "$v" &
done
wait
echo "$(date +%T) all variants done"
