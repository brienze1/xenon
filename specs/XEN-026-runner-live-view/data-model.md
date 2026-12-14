# Data Model: Runner live view (XEN-026)

Domain types live in `internal/domain/entity/` and `internal/domain/enums/`, one type per file per
`entities.md` / `enums.md`. Names below are the Go names. The JSON names are in `contracts/`.

## New enums

| Enum package | Values | Used by |
|---|---|---|
| `runrowstate` (`enums.RunRowState`) | `pending`, `running`, `not_run`, `executed` | `RunListedRow.State` |
| `runstepphase` (`enums.RunStepPhase`) | `pre_request`, `request`, `post_response` | `RunRowStep.Phase` |
| `runstepstate` (`enums.RunStepState`) | `waiting`, `running`, `passed`, `failed`, `not_run`, `stopped` | `RunRowStep.State` |
| `runcheckkind` (`enums.RunCheckKind`) | `test`, `send_request` | `RunCheck.Kind` |
| `runcheckstate` (`enums.RunCheckState`) | `waiting`, `running`, `passed`, `failed`, `skipped`, `done`, `not_run` | `RunCheck.State` |

Each has a `Get…(string)` parser with an `unknown` fallback and a `_test.go`, like `runrowoutcome`.
`RunRowOutcome` is **not** changed: Pending/Running/Not run are listing states, not outcomes.

## Changed entities

### `entity.Run` (`run.go`)

| Field | Type | Notes |
|---|---|---|
| `Planned` *(new)* | `[]RunPlannedRow` | Snapshot of `functionalRun.rows` at start. Empty for performance runs and for runs stored before XEN-026. |

New methods:
- `Exported() Run`: a copy with `Planned` cleared, each row's `Position`, `Steps` cleared, and
  `Progress.Position`, `RowStartedAt`, `Live` cleared. Used by the JSON export and the MCP `runs`
  tool (FR-023).
- `Starting(row, position, iteration, at)` *(changed signature)*: also sets
  `Progress.Position = position`, `Progress.RowStartedAt = at`, and
  `Progress.Live = NewRunRowLive()`.
- `Record(row, at)` *(unchanged contract)*: also clears `Progress.Live` and `RowStartedAt`.
- `Continue(position int)` *(new)*: sets `Progress.Position` to where the iteration continues
  after a row, called with `NextRunPosition`'s result. The next iteration starts at 0.
- `ChangeLive(change func(*RunRowLive))` *(new)*: applies a change to `Progress.Live` when a row is
  running. It does nothing otherwise.

### `entity.RunProgress` (`run_progress.go`)

| Field | Type | Notes |
|---|---|---|
| `Position` *(new)* | `int` | Plan position of the Running row while a row runs; else where the current iteration continues. |
| `RowStartedAt` *(new)* | `time.Time` | Zero when no row is running. |
| `Live` *(new)* | `*RunRowLive` | Nil when no row is running. Not persisted. |

### `entity.RunRowResult` (`run_row_result.go`)

| Field | Type | Notes |
|---|---|---|
| `Position` *(new)* | `int` | Plan position of the executed row. |
| `Steps` *(new)* | `[]RunRowStep` | Only on a row cancelled mid-way (FR-021). Checks are cleared. |

`NewRunRowResult(index, iteration, position, row)` takes the position.
`Cancelled()` gets a sibling `CancelledAt(live *RunRowLive)` that sets `Steps =
live.StoppedSteps()`.

### `entity.ScriptContext` (`script_context.go`)

| Field | Type | Notes |
|---|---|---|
| `Tests` *(new)* | `ScriptTestSink` (`func(TestResult)`) | Called for every `pm.test` as it is recorded. Nil means no live tests. |

## New entities

### `RunPlannedRow` (`run_planned_row.go`)

`Position int`, `Number int`, `Name`, `Method`, `AliasName string`, `FolderPath []string`.
Built by `NewRunPlannedRows(rows []RunPlanRow) []RunPlannedRow`. The alias name comes from
`RunPlanRow.Aliases` matching `AliasID`, and is empty for Default.

### `RunListedRow` (`run_listed_row.go`)

`Iteration int`, `Position int`, `State enums.RunRowState`, `ResultIndex int` (index into
`Run.Rows` when `State == executed`, else `-1`), plus `Name`, `Method`, `AliasName`, `FolderPath`
copied from the planned row.

`ListRunRows(run Run) []RunListedRow`: the FR-006/FR-007 algorithm. It returns
`nil` when `run.Planned` is empty (FR-024: the UI falls back to `rows`). Per iteration
`it` in `0..Iterations()-1`:

1. `executed` = rows with `Iteration == it`, in `Index` order.
2. Walk `executed`. Before each row at position `q`, insert as `not_run`, in plan order, every
   position `p` in `(prev, q)` (prev = last listed position, starting at −1) that has no executed
   row in `it` and is not listed yet in `it`. Then list the row as `executed`.
3. If `it` is the current iteration and the run is active:
   - if a row is running (`RowStartedAt` set), insert `not_run` for `(prev, Position)` as in step 2,
     then list `Position` as `running`, then list `pending` for every position `> Position`;
   - else insert `not_run` for `(prev, Position)`, then list `pending` for every position
     `≥ Position`.
4. If `it` is ended (`it` < current iteration, or the run is finished), append `not_run` for
   every position not listed in `it`, in plan order.
5. If `it` is after the current iteration and the run is active, list every position as `pending`.

A finished run whose last iteration stopped part-way uses step 4 for it, so its pending rows
become `not_run` (FR-007, FR-020).

### `RunRowLive` (`run_row_live.go`)

`Steps []RunRowStep`, `Console []ConsoleEntry` (most recent 500), `EarlierConsole int`.

Methods (each is a pure state transition):
- `Plan(steps []RunRowStep)`: sets the steps, all `waiting`, with their expected checks `waiting`.
- `StartStep(i)` / `FinishStep(i, failed bool, tests []TestResult)`: moves step `i` to `running` /
  `passed|failed`. `FinishStep` reconciles `tests` (the script's final `ScriptRun.Tests`) with the
  checks: any test not yet applied is applied (legacy `tests[...]`). Then every still-`waiting`
  expected check becomes `not_run` (FR-016).
- `SkipRest(from int)`: every step from `from` on becomes `not_run`
  (`pm.execution.skipRequest`, or a script error that stops the send).
- `RecordTest(i, test)`: FR-015 matching for tests. A passed test is `passed`, a failed one
  `failed` with `ErrorMessage`, a skipped one `skipped`. An unmatched test is appended
  (`Expected=false`).
- `StartRequest(i, method, url)` / `FinishRequest(i, ref int, failed bool)`: FR-015 matching for
  `pm.sendRequest`. It returns the check's index `ref` so the finish updates the same check
  (`done`, or `failed` on a transport error).
- After every transition on a `running` step, the domain re-derives the step's **cursor**
  (FR-014). If a `pm.sendRequest` check is in flight, it stays `running`. Otherwise the first
  `waiting` check after the last resolved check is `running`, and any other `running` test check
  goes back to `waiting`.
- `Log(entries ...ConsoleEntry)`: appends, keeping the last 500 and counting the dropped ones in
  `EarlierConsole`.
- `StoppedSteps() []RunRowStep`: copy of the steps without checks. The `running` step becomes
  `stopped`, and `waiting` steps become `not_run`.

### `RunRowStep` (`run_row_step.go`)

`Phase enums.RunStepPhase`, `OwnerKind enums.ScriptOwnerKind` (empty for the request step),
`OwnerName string`, `State enums.RunStepState`, `Checks []RunCheck`.

Built by `NewRunRowSteps(pre []ScriptScanned, post []ScriptScanned) []RunRowStep`: the pre-request
scripts, one `request` step, then the post-response scripts.

### `RunCheck` (`run_check.go`)

`Kind enums.RunCheckKind`, `Label string`, `LiteralName string` (empty when non-literal),
`Method`, `URL string` (literal sendRequest only), `State enums.RunCheckState`,
`Error string`, `Expected bool`.

Label rules (FR-013): literal test name, or `Test #n`; `METHOD url`, or `pm.sendRequest #n`.
`n` counts calls of that kind in the script, from 1.

### `ScriptScan` / `ScannedCall` (`script_scan.go`)

`ScriptScan{Calls []ScannedCall}`, with `ScannedCall{Kind enums.RunCheckKind, Name, Method, URL string, Literal bool}`.
`ScriptScanned{Script ScriptRef, Scan ScriptScan}` pairs a script with its scan for `NewRunRowSteps`.

## Validation and invariants

- At most one listed row is `running` (FR-003). It follows from `RowStartedAt` being the only
  source of `running`.
- `ResultIndex` is `-1` unless `State == executed`.
- A check never goes from `not_run` or a finished state back to `waiting`. `RecordTest` only
  matches `waiting`/`running` checks.
- `RunRowLive` is nil whenever `RowStartedAt` is zero.
- Masking: entries reaching `Log`/`RecordTest` are masked by `sendRun` before the observer sees
  them, with `r.mask(r.secretsOf(execution))`, the same masking the finished row uses (FR-019).

## State transitions

```
Listed row:  pending ──start──▶ running ──record──▶ executed
             pending ──run ends / iteration ends──▶ not_run
             not_run (current iteration) ──backward jump to ≤ it──▶ pending

Step:        waiting ─▶ running ─▶ passed | failed
             waiting ─▶ not_run              (skipRequest, error stop, never reached)
             running ─▶ stopped              (run stopped; stored on the cancelled row)

Check:       waiting ─▶ running ─▶ done | failed        (pm.sendRequest)
             waiting ─▶ passed | failed | skipped       (pm.test)
             waiting ─▶ not_run                         (step finished without it)
```
