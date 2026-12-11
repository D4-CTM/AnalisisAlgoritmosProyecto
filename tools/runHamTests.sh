#!/bin/bash
set -euo pipefail

MAX_VERTICES="${1:-2000}"
RUN_ID="$(date +%F_%H%M%S)"

make build cmd
../tools/testBranching.sh

echo "# Running default graphs test"
./bin/cmd -graphs 0 -graph-output benchmark/data/default.jsonl -csv-output benchmark/runs/default-$RUN_ID.csv -solvers brute,branching -timeout-on 10s

echo "# Running sparse graphs test"
./bin/cmd -graphs 0 -graph-output benchmark/data/sparse.jsonl -csv-output benchmark/runs/sparse-$RUN_ID.csv -solvers brute,branching -timeout-on 10s

echo "# FHCP graphs running in the backround [benchmark/runs/step$MAX_VERTICES-fhcp$RUN_ID]"
nohup bash -c '
    ./bin/cmd -graphs 0 -graph-output benchmark/data/fhcp -max-vertices "$1" -csv-output "benchmark/runs/fhcp$1-$2.csv" -solvers branching -timeout-on 30s
    status=$?
    notify-send "FHCP benchmark finished" "fhcp$1-$2, exit code $status"
' _ "$MAX_VERTICES" "$RUN_ID" > "benchmark/runs/fhcp$MAX_VERTICES-$RUN_ID.log" 2>&1 &
