#!/bin/bash
# Runs the branchingSolver, posa, reductions, pathCover, windows, bfs, drawer and Hamiltonian benchmark CLI tests.
# Usage, from the repo root: tools/testBranching.sh [--full] [extra go test flags, e.g. -run TestValid -v]
#   default: -short, small graphs only (n <= 12), 60 s limit
#   --full:  every test, including the large graphs and the many random trials
set -euo pipefail

cd "$(dirname "$0")/../backend"

mode=(-short -timeout 60s)
if [ "${1:-}" = "--full" ]; then
    mode=(-timeout 30m)
    shift
fi

go vet ./lib/solvers/hamiltonian/branchingSolver/... ./lib/solvers/hamiltonian/posa/... ./lib/solvers/hamiltonian/reductions/... ./lib/solvers/hamiltonian/pathCover/... ./lib/solvers/hamiltonian/windows/... ./lib/structures/bfs/... ./lib/structures/graphs/drawer/... ./src/cmd/hamiltonian/...
go test "${mode[@]}" "$@" ./lib/solvers/hamiltonian/branchingSolver/... ./lib/solvers/hamiltonian/posa/... ./lib/solvers/hamiltonian/reductions/... ./lib/solvers/hamiltonian/pathCover/... ./lib/solvers/hamiltonian/windows/... ./lib/structures/bfs/... ./lib/structures/graphs/drawer/... ./src/cmd/hamiltonian/...
