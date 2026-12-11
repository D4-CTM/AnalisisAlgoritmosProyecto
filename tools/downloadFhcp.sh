#!/bin/bash
# Downloads the FHCP Challenge Set (1001 .hcp graphs, all Hamiltonian) and its solutions.
# Usage, from the repo root: tools/downloadFhcp.sh [destination dir]
# Default destination: backend/benchmark/data/fhcp (gitignored); solutions go next to it, in fhcp-solutions, so the
# benchmark (which walks the graph folder) never reads them. Needs curl and 7z.
set -euo pipefail

dest="${1:-backend/benchmark/data/fhcp}"
sols="${dest%/}-solutions"
base="https://sites.flinders.edu.au/flinders-hamiltonian-cycle-project/wp-content/uploads/sites/18/2020/01"

for tool in curl 7z; do
    command -v "$tool" > /dev/null || { echo "missing $tool" >&2; exit 1; }
done

mkdir -p "$dest" "$sols"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

curl -fL --retry 3 -o "$tmp/FHCPCS.7z" "$base/FHCPCS.7z"
curl -fL --retry 3 -o "$tmp/FHCPCS_sols.7z" "$base/FHCPCS_sols.7z"

# -e drops the archive's folders, so every graph lands directly in $dest.
7z e -y -o"$dest" "$tmp/FHCPCS.7z" > /dev/null
7z e -y -o"$sols" "$tmp/FHCPCS_sols.7z" > /dev/null

echo "graphs: $(find "$dest" -maxdepth 1 -name '*.hcp' | wc -l) in $dest"
echo "solutions: $(find "$sols" -type f | wc -l) in $sols"
