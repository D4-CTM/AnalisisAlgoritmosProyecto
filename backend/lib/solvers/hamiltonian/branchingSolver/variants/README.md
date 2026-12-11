# Branching solver variants

Experiments on the branching solver: each `<name>.patch` changes a few lines of the solver, so its effect can be measured
against the unpatched code (`base`). They're patches rather than versions so the solver itself carries no switches.

Run them all, from anywhere (builds `backend/bin/cmd-<name>` for each, then benchmarks them in parallel):

```bash
tools/runVariants.sh              # base and every patch
tools/runVariants.sh base nogive  # only some
```

Results land in `backend/benchmark/runs/variants/<name>-<dataset>.csv` and `<name>-<dataset>-stats.jsonl` (see
[Stats](../../../../../../docs/HamiltonianCycleAproaches/BranchingSolver/BranchingSolver.md#stats-what-each-part-did)).
Compare each variant with `base` graph by graph: a variant that finds every graph `base` finds, in similar time, shows its
part can go.

No patches are pending: the first round's are either the code now or, for the restart count, a CLI flag (`-restarts`).
Add a new `<name>.patch` here to test another change.

## Results of the first round (2026-12-11)

Run on FHCP ≤ 2000 (30 s), default and sparse (10 s), all variants in parallel on a busy machine, so graphs are compared
only where both runs finished. Default and sparse: every variant found exactly the graphs `base` found.

| Variant | FHCP found (both finished) | Lost | Gained | Time vs `base` | Verdict |
| --- | --- | --- | --- | --- | --- |
| `nofree`: no retry that lets the window break pieces apart | 138 of 325 (`base` 138) | 0 | 0 | 27.7 vs 29.2 min | Applied |
| `onewindow`: no ≤ 12-vertex window first, only the ≤ 20 one | 138 of 325 (`base` 138) | 0 | 0 | 29.2 vs 29.2 min | Applied |
| `nogive`: no `give` | 141 of 322 (`base` 135) | 11 | 17 | 22.5 vs 28.7 min | Applied |
| `restarts1000`: 1,000 restarts instead of 100 | 156 of 214 (`base` 138) | 0 | 18 | 15.5 vs 3.4 min, plus 123 timeouts | Now `-restarts` |
| `dfs`: first line from a DFS tree | 21 of 311 (`base` 138) | 106 | 3 | 35.3 vs 29.2 min | Kept as `-solvers branching-dfs` |

The three applied patches became the code and `restarts1000` became the `-restarts` flag, so none exists as a patch any
more; the code before them is in git history. Together (without `give`, the retry and the small window), the new code
found 141 graphs in 14.5 min with 9 timeouts.
The DFS line covers 98.4% of the vertices at the median but leaves short pieces far from their neighbours on the line,
which `take` can't place: 5× its calls and 4× the rotations, and 0 of 53 cubic graphs (BFS: 34).

The starting-line comparisons are versions, not patches, because the final benchmark (`tools/runFinal.sh`) runs them:
`-solvers branching-dfs` (a DFS tree instead of the BFS tree) and `-solvers branching-notree` (no tree).

A patch only applies to the code it was made on. If one stops applying, `runVariants.sh` says so; remake it from the
current code.
