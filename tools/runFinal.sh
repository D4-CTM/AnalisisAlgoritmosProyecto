#!/bin/bash
# The final benchmark for the essay: every Hamiltonian solver that matters on default, sparse and the whole FHCP set
# (1,001 graphs), one process per solver, all in parallel. It answers two questions:
#   - is the branching solver more than the sum of its parts? (branching against posa, reductions, pathcover,
#     pathcover-restarts and windows, graph by graph)
#   - does the BFS tree help? (branching-debug = BFS line, branching-dfs = DFS line, branching-notree = no tree)
# The exact solvers (brute force and Held-Karp) run on the seeded sets only, as the ground truth and to compare them.
# Output in backend/benchmark/runs/final-<run id>/: <solver>-<dataset>.csv, the branching versions' stats lines in
# <solver>-<dataset>-stats.jsonl, and anything else they printed in <solver>-<dataset>.log.
set -uo pipefail
cd "$(dirname "$0")/../backend"

# Restarts for the branching versions and pathcover-restarts. 1000 found 18 more FHCP <= 2000 graphs than 100 (measured
# before closeRotations) at the cost of running every miss to the timeout, so 100 it is. Override with
# RESTARTS=1000 tools/runFinal.sh.
RESTARTS=${RESTARTS:-100}
RUN_ID="$(date +%F_%H%M%S)"
OUT="benchmark/runs/final-$RUN_ID"
mkdir -p "$OUT"
make build cmd
export BRANCHING_STATS=1

# run <solver> <dataset name> <graph input> <timeout>
run() {
    local solver=$1 ds=$2 input=$3 timeout=$4
    ./bin/cmd -graphs 0 -graph-output "$input" -csv-output "$OUT/$solver-$ds.csv" -solvers "$solver" \
        -timeout-on "$timeout" -restarts "$RESTARTS" 2> "$OUT/$solver-$ds.stderr"
    grep '^{' "$OUT/$solver-$ds.stderr" > "$OUT/$solver-$ds-stats.jsonl"
    grep -v '^{' "$OUT/$solver-$ds.stderr" > "$OUT/$solver-$ds.log"
    rm "$OUT/$solver-$ds.stderr"
}

# every dataset for one solver; the exact solvers only get the seeded sets: FHCP is far beyond brute force, and
# Held-Karp rejects graphs over 28 vertices
per_solver() {
    local solver=$1
    run "$solver" default benchmark/data/default.jsonl 10s
    run "$solver" sparse benchmark/data/sparse.jsonl 10s
    if [[ $solver != brute && $solver != held ]]; then
        run "$solver" fhcp benchmark/data/fhcp 30s
    fi
    echo "$(date +%T) $solver done"
}

echo "$(date +%T) final run into $OUT, $RESTARTS restarts"
for solver in brute held branching-debug branching-dfs branching-notree posa reductions pathcover pathcover-restarts windows; do
    per_solver "$solver" &
done
wait
echo "$(date +%T) all solvers done"
notify-send "Final benchmark finished" "$OUT" 2>/dev/null || true
