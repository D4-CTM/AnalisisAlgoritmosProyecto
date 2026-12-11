# AGENTS.md

Guide for agents (and people) working on this repo: an algorithm analysis project that solves NP problems (Hamiltonian cycle first; knapsack, TSP or others later), exposes them through an HTTP API, and benchmarks them with a CLI.

Read [README.md](README.md) for what the API and CLI do. This file is about **how the code is organized and how to change it without breaking it**.

## Ground rules

1. **No change may break a previous test.** `go test ./...` passes before your change and must pass after it. Never delete, skip or loosen an existing test to make a change pass. If a signature changes, update the call sites in the tests and keep every assertion.
2. **Nothing that already works may change behavior unannounced.** That covers the API (routes, JSON fields, status codes), the CLI (flag names, defaults, CSV columns, the JSONL format) and solver answers.
3. **Build in parts.** For a feature that spans several layers (solver → dispatcher → CLI → route), do one layer, test it, and stop for review before the next one.
4. **Don't commit** unless asked.

## Commands
Everything runs from `backend/`:

```bash
make run web                       # HTTP API on :5461
make run cmd ARGS="-h"             # benchmark CLI
make build web | make build cmd    # -> bin/web, bin/cmd

go vet ./...
go test ./...
gofmt -l .                         # list.go and optional.go are already flagged: not ours, leave them
```

Before handing work back, run `go vet ./...` and `go test ./...`. Run `gofmt` on every file you touched.

## Layout

```
backend/
├── Makefile
├── src/
│   ├── web/                        HTTP server (gin)
│   │   ├── main.go                 registers routes only
│   │   └── routes/                 one file per route group; gin handlers
│   └── cmd/                        benchmark CLI (package main)
│       ├── main.go                 main(): pick the problem, parse flags, generate, benchmark
│       ├── cli.go                  Benchmarker interface + `problems` dispatcher
│       ├── flags.go                flags shared by every problem (-problem, -graphs, -graph-output, -csv-output)
│       └── hamiltonian/            one folder per problem
│           ├── flags.go            New(fs): the problem's own flags
│           └── hamiltonianBenchmark.go   GenerateDataset + Benchmark
└── lib/
    ├── solvers/
    │   ├── solver.go               SolverFunc, ExecuteSolver, Arg
    │   └── hamiltonian/            one folder per problem
    │       ├── hamiltonian.go      helpers shared by the problem's solvers (GraphOnly)
    │       ├── bruteForce/         one folder per algorithm: dispatcher.go + v1.go, v2.go, … + tests
    │       ├── heldKarp/
    │       ├── pathCover/          path cover; pathCover/core holds the State, stage loop and test graphs every solver below uses
    │       ├── posa/               Pósa's random rotation-extension baseline (algorithm in core/)
    │       ├── reductions/         forced-edge propagation (algorithm in core/)
    │       ├── windows/            exact searches on windows of the line (algorithm in core/)
    │       └── branchingSolver/    composes reductions, pathCover and windows
    ├── structures/
    │   ├── graphs/graph/           Graph interface; matrix, list, bitmap
    │   ├── graphs/creator/         graph generators (random, hamiltonian)
    │   ├── graphs/drawer/          mermaid / dot output
    │   └── bfs/                    BFS tree the path cover's starting line is built from
    └── optional/
docs/                               algorithm write-ups (some in Spanish)
```

## Code style

Copy what's already there. In particular:

- **The dispatcher pattern.** Every family of interchangeable things is a `map[string]X` plus a `GetX(name) (X, error)`. Examples: `creator.GetCreator`, `drawer.GetFormat`, each solver's `GetSolver`, and the CLI's `problems`. Adding one is a new map entry, with no `switch` to edit. Solvers also have `DEFAULT_VERSION`, used when the name is `""`.
- **Naming.**
  - Folders are camelCase (`bruteForce/`). Packages are lowercase (`package bruteforce`) and imported with a short alias (`bf`, `hk`, `bp`).
  - Constants are `UPPER_SNAKE_CASE` (`MAX_VERTICES`, `DEFAULT_VERSION`).
  - Versions are files named `v1.go`, `v2.go`, with functions `SolverV1` / `V1`.
- **Error messages** start with a capital letter and name what was expected: `fmt.Errorf("Invalid solver version %q. Expected: v1 or v2", v)`. The CLI's flag validation errors are lowercase, because `flag` prefixes them.
- **Comments.**
  - Every exported item and every non-obvious helper gets a doc comment that states what it does or returns. Parameters go in backticks.
  - No comments that narrate the code.
- **Crediting.** Decide who a function belongs to:
  1. **The user's:** the main idea, or a large part of the body, came from the user. Add no credit line, even if an agent typed it.
  2. **The agent's:** the idea came from the agent and the user had no heavy say in it ("vibe coded"). End the doc comment with `// Function created by <agent>`, naming the agent that wrote it (e.g. `// Function created by claude`), as in `pathCover/core/stats.go`.

  Keep existing credit lines as they are. When an agent rewrites a user's function, it stays the user's unless the idea itself changed.
- **Minimal code.**
  - Reuse the existing types and helpers (`graph.Graph`, `graph.ToBitMap`, `creator.*`, `BfsTree` methods) before writing new ones.
  - Don't add structs just for abstraction.
  - **Loop or recursion: take the path of least resistance.**
    - Write a plain loop when it works with state the code already manages (visited vertices, the current head, an index) and needs no extra setup: no new data structure such as an explicit stack, and no rewriting of surrounding code.
    - Use recursion when it makes the algorithm or its idea simpler, e.g. backtracking whose undo step follows the call stack (`bruteForce`).
    - Don't convert one into the other just for the sake of it.
- **Tests** use the standard library `testing` package only. They are small and direct, with table loops where useful. No assertion libraries and no invariant-checking frameworks.
- **Graphs.** Solvers accept any `graph.Graph`. Exact solvers convert it with `graph.ToBitMap` (a no-op for bitmaps), and benchmarks store graphs as bitmaps.
- **Commits** look like `Type(scope): summary`, where Type is `Feat`, `Fix`, `Refactor` or `Docs`.

## How solvers work

Every solver, for every problem, reaches the outside world as a `solvers.SolverFunc` (`lib/solvers/solver.go`):

```go
type SolverFunc func(ctx context.Context, args ...any) (bool, error)
func ExecuteSolver(ctx context.Context, solve SolverFunc, args ...any) (bool, time.Duration, error)
func Arg[T any](args []any, i int) (T, error)    // required argument
func OptArg[T any](args []any, i int) (T, error) // optional: missing or nil gives T's zero value
```

- **Timing lives only in `ExecuteSolver`.** Solvers never call `time.Now()`.
- **Solvers must honor `ctx`.** Every loop that can run long checks `ctx.Err()` and returns it.
  - A hot loop checks every 2^16 iterations through a counter, as in `bruteForce/v2.go` and `heldKarp/v1.go`.
  - A cheaper or coarser loop checks on every pass, as in `branchingSolver`'s `build`.
  - This is what makes `-timeout-on` and HTTP client disconnects work. A solver that ignores `ctx` hangs the benchmark.
- **Solvers keep typed signatures,** e.g. `SolverV2(ctx context.Context, g graph.Graph) (bool, error)`. The dispatcher adapts them to `SolverFunc`, unpacking `args` with `solvers.Arg`. Each dispatcher documents what args its versions take.
- **`bool` is the answer to the decision problem.** For a heuristic (`branchingSolver`), `false` means "not found", not "none exists".
- **The degree ≤ 1 error is intended.** It is an early stop shared by the Hamiltonian solvers, so don't turn it into `false`. If a richer result is ever needed, the agreed alternative is a `uint8` status enum, and that is a discussion to have before coding it.

### Returning more than a bool
When a solver should also hand back what it found (the picked items in knapsack, the tour in TSP, the cycle), `SolverFunc` stays as it is. Instead, the caller passes a **pointer to the output** as an argument and the solver fills it in:

```go
var picked []uint32
ok, dur, err := solvers.ExecuteSolver(ctx, solve, items, capacity, target, &picked)

// in the dispatcher
out, err := solvers.OptArg[*[]uint32](args, 3)
```

Whether a problem returns its result this way or through some other argument is the user's decision. When the pointer is used, follow these rules:

1. **Optional.** Read it with `OptArg`. A `nil` or missing pointer means only the answer is needed, so the solver skips building the result. That lets the benchmark time just the decision.
2. **Valid only on success.** The output holds a result only when `err == nil`, and for a found-something result such as a subset or tour, only when the answer is `true`. After a timeout or error its contents are undefined, so callers never use a partial result.
3. **Last.** It goes after the inputs, so existing argument indexes never move.
4. **Documented.** The exact pointer type (e.g. `*[]uint32`) is part of the dispatcher's documented args. A caller passing another type gets an error from `OptArg`.

## Adding a solver

### A new version of an existing algorithm
1. Add `vN.go` next to the others, with a typed function such as `SolverVN(ctx, g graph.Graph) (bool, error)`.
2. Register it in that package's `versions` map in `dispatcher.go`. Use `hamiltonian.GraphOnly(SolverVN)` if it only needs the graph. Update the "Expected: …" error message.
3. Don't change `DEFAULT_VERSION` unless asked. The API and the CLI both use it.
4. Tests: add the version to the package's test table, so it runs on every existing case. Add a cancellation test that passes an already-cancelled `ctx` and expects `context.Canceled`.

### A new algorithm for an existing problem
1. Create `lib/solvers/<problem>/<algorithm>/` with `dispatcher.go` (`versions` map, `DEFAULT_VERSION`, `GetSolver`), `v1.go` and `v1_test.go`.
2. Test it against the ground truth. For the Hamiltonian cycle that is `bruteforce.SolverV2` on graphs from `creator.Random` and `creator.Hamiltonian`, across matrix, list and bitmap. See `heldKarp/v1_test.go`.
   - `creator.Hamiltonian` always plants the cycle `0 → 1 → … → n-1`. Test order-dependent solvers from a random root or on shuffled labels, so they don't pass by luck.
3. To benchmark it, add one entry to `solverTable` in `src/cmd/<problem>/<problem>Benchmark.go`: the flag name, the CSV name, its `GetSolver`, and any extra args after the graph. Also add the name to the `-solvers` help text and validation message.
4. To serve it over HTTP, add a handler in `src/web/routes/` and register it in `src/web/main.go`. See [Web routes](#web-routes).

### A new problem (knapsack, TSP, …)
1. **Solvers.**
   - Create `lib/solvers/<problem>/`, holding a `<problem>.go` for shared helpers (the equivalent of `GraphOnly`) and one folder per algorithm, as above.
   - Phrase the problem as a decision problem so it fits `(bool, error)`. For example, knapsack: "is there a subset with weight ≤ W and value ≥ K?"; TSP: "is there a tour of cost ≤ B?". Pass the instance and the bound as args.
   - If it should also return what it found (an optimal value, the picked items, a tour), use an output pointer argument: see [Returning more than a bool](#returning-more-than-a-bool). Don't change `SolverFunc` without discussing it first: that touches every solver, both programs and the tests.
2. **Instance types and generators.**
   - Reuse `lib/structures/graphs` when the instance is a graph (TSP uses the weighted matrix or list, not the bitmap).
   - Otherwise add `lib/structures/<instance>/` with its type and generators, following the `creator` dispatcher pattern.
3. **CLI.** See the next section.

## Extending the CLI without breaking it

`src/cmd/main.go` reads `-problem` first (`problemOf`). It then registers the shared flags plus **only that problem's flags** on a single `flag.FlagSet`, parses it, and calls `GenerateDataset` when `-graphs` > 0, then `Benchmark`.

To add a problem:
1. Create `src/cmd/<problem>/`:
   - `flags.go`: `func New(fs *flag.FlagSet) *Benchmark` registers the problem's flags on `fs` with defaults, and returns the struct their values land in. Validate values inside `fs.Func` callbacks, so bad input fails at parse time. Reuse `parseRange` for `min-max` flags; move it to a shared package if a second problem needs it.
   - `<problem>Benchmark.go`: implements `GenerateDataset(output string, samplesAmount uint32) error` and `Benchmark(output, samplePath string) error`.
2. Register it with one entry in the `problems` map in `src/cmd/cli.go`. Nothing else in `main.go` or `flags.go` should need to change.
3. Follow the Hamiltonian benchmark's conventions:
   - The dataset is JSONL with one `record` per line, written through `bufio` and read back with `json.Decoder`.
   - Each run goes through `ExecuteSolver` under a `context.WithTimeout`.
   - `solver_time_ns` is written in **nanoseconds**.
   - A failed run (timeout, rejected instance) is logged to stderr and gets **no row**.
   - Flush the CSV after each instance, so an interrupted run keeps its rows.
   - Parent directories are created with `os.MkdirAll`.
4. Add a round-trip test like `hamiltonianBenchmark_test.go`: generate a small dataset in `t.TempDir()`, benchmark it, and check the row count and that the exact solvers agree.

What must not break:
- **Shared flag names** (`-problem`, `-graphs`, `-graph-output`, `-csv-output`) are reserved. A problem that registers one of these names makes `flag` panic at startup.
  - Two problems may reuse each other's names (`-timeout-on`), because only one problem's flags are registered per run.
- **Existing flags** keep their names, syntax and default meaning. Add new flags instead of repurposing old ones.
- **An existing problem's CSV header and column order** never change, because analysis queries (duckdb) depend on them. Add columns only at the end, and only when asked.
- **The `solver_type` value an existing solver writes** never changes.
- **Existing JSONL datasets** must keep loading. You may add record fields, but never rename or remove them.

## Web routes

- **Handlers live in `src/web/routes/`.** Only the web app uses them; `lib/` and `src/cmd/` never import them.
  - Bad input answers `400` with `gin.H{"error": err.Error()}` and returns.
  - Graph bodies are read with `parseGraph(c)`, which handles `:graphType`, `?useBitmap` and the 32 MiB body cap.
- **Solvers run through `solvers.ExecuteSolver(c.Request.Context(), solve, args...)`,** so a client that disconnects stops the search.
- **Routes are registered only in `src/web/main.go`.**
  - Existing paths and response fields stay as they are.
  - When you add or change an endpoint, update the README's endpoint table and its section.

## Docs

- **`README.md`**: user-facing documentation (how to run, endpoints, CLI flags, formats). Update it in the same change as the behavior it describes.
- **`docs/`**: algorithm write-ups. The docs describe the code as it is; what was removed goes to `docs/HamiltonianCycleAproaches/changeLog.md`. The branching solver's design belongs to the user; don't change its documented rules without them.
