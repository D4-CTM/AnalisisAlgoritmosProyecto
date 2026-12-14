#!/bin/bash
# Pair betting benchmark tiers, like the clique ones in docs/benchmark/: each tier is a seeded JSONL dataset plus the
# CSV report of bruteForce (exact) and cycleGreedy (heuristic) on it. The tiers run in parallel.
#   Default: the CLI's default sizes.     Hard: bruteForce takes milliseconds.
#   Scaling: hundreds of milliseconds.    Stress: seconds per instance, close to bruteForce's limit.
# Output in docs/benchmark/pairBetting/raw/pairBetting<Tier>.{jsonl,csv}. Failed runs (timeouts) are logged to
# stderr and get no row. Summaries and charts: docs/benchmark/pairBetting/README.md.
set -euo pipefail
cd "$(dirname "$0")/../backend"

OUT=../docs/benchmark/pairBetting/raw
mkdir -p "$OUT"
make build cmd

# tier <name> <instances> <candidates> <orders> <seed> <timeout>
tier() {
    local name=$1 n=$2 cand=$3 orders=$4 seed=$5 timeout=$6
    ./bin/cmd -problem pairBetting -graphs "$n" -candidates "$cand" -orders "$orders" -target 1 -seed "$seed" \
        -solvers bf,greedy -timeout-on "$timeout" \
        -graph-output "$OUT/pairBetting$name.jsonl" -csv-output "$OUT/pairBetting$name.csv"
}

tier Default 200 3-6 6-12 1 1m &
tier Hard 100 6-8 14-18 2 1m &
tier Scaling 60 8-10 18-24 3 1m &
tier Stress 30 10-11 24-26 4 2m &
wait
