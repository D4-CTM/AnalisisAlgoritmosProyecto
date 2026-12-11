#!/bin/bash
set -euo pipefail

MAX_VERTICES="${1:-2000}"
RUN_ID="$(date +%F_%H%M%S)"

make build cmd
# branching-debug is branching plus its stats: with BRANCHING_STATS set it prints one JSON line per graph to stderr,
# kept in benchmark/runs/<dataset>-$RUN_ID-stats.jsonl (docs/HamiltonianCycleAproaches/BranchingSolver/BranchingSolver.md, "Stats")
../tools/testBranching.sh

echo "# Running default graphs test"
BRANCHING_STATS=1 ./bin/cmd -graphs 0 -graph-output benchmark/data/default.jsonl -csv-output benchmark/runs/default-$RUN_ID.csv -solvers brute,branching-debug -timeout-on 10s \
    2> >(grep '^{' > benchmark/runs/default-$RUN_ID-stats.jsonl)

echo "# Running sparse graphs test"
BRANCHING_STATS=1 ./bin/cmd -graphs 0 -graph-output benchmark/data/sparse.jsonl -csv-output benchmark/runs/sparse-$RUN_ID.csv -solvers brute,branching-debug -timeout-on 10s \
    2> >(grep '^{' > benchmark/runs/sparse-$RUN_ID-stats.jsonl)

echo "# FHCP graphs running in the backround [benchmark/runs/fhcp$MAX_VERTICES-$RUN_ID]"
nohup bash -c '
    BRANCHING_STATS=1 ./bin/cmd -graphs 0 -graph-output benchmark/data/fhcp -max-vertices "$1" -csv-output "benchmark/runs/fhcp$1-$2.csv" -solvers branching-debug -timeout-on 30s \
        2> >(grep "^{" > "benchmark/runs/fhcp$1-$2-stats.jsonl")
    status=$?
    notify-send "FHCP benchmark finished" "fhcp$1-$2 Status $status."
' _ "$MAX_VERTICES" "$RUN_ID" > "benchmark/runs/fhcp$MAX_VERTICES-$RUN_ID.log" 2>&1 &
