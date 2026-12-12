#!/bin/bash
# Writes one CSV row per FHCP graph: graph_id (as the benchmark CSV spells it), vertices, edges, min_degree and
# max_degree, so benchmark results can be grouped by size and degree with duckdb.
# Usage, from the repo root: tools/fhcpMeta.sh [graph dir] [output csv]
# Defaults: backend/benchmark/data/fhcp and backend/benchmark/data/fhcp-meta.csv (both gitignored).
#
# Example, joined with a benchmark run:
#   duckdb -c "select min_degree, max_degree, count(*) graphs, sum(is_hamiltonian::int) found
#              from 'backend/benchmark/runs/step6-fhcpfull.csv' join 'backend/benchmark/data/fhcp-meta.csv' using (graph_id)
#              group by all order by all"
set -euo pipefail

src="${1:-backend/benchmark/data/fhcp}"
out="${2:-backend/benchmark/data/fhcp-meta.csv}"

[ -d "$src" ] || { echo "no graph dir $src (run tools/downloadFhcp.sh)" >&2; exit 1; }
mkdir -p "$(dirname "$out")"

{
    echo "graph_id,vertices,edges,min_degree,max_degree"
    for f in "$src"/*.hcp; do
        # The .hcp files have Windows line endings.
        tr -d '\r' < "$f" | awk -v id="$(basename "$f"):0" '
            /^DIMENSION/ { n = $3 }
            /^[0-9]+ [0-9]+$/ { m++; deg[$1]++; deg[$2]++ }
            END {
                mn = n > 0 ? 1e9 : 0; mx = 0
                for (v = 1; v <= n; v++) { d = deg[v] + 0; if (d < mn) mn = d; if (d > mx) mx = d }
                print id "," n "," m "," mn "," mx
            }'
    done
} > "$out"

echo "wrote $(($(wc -l < "$out") - 1)) graphs to $out"
