# Research: Runner live view (XEN-026)

All findings verified against `origin/main` @ `23dd365` on 2026-12-14. Nothing is left open.

## R1. How live state reaches the UI

**Decision**: Carry the live state (the running row, its start time, the position where the
iteration continues, and the running row's steps/checks/console) in `entity.Run.Progress` and so
in the existing `runner:progress` event. Publish progress when a row **starts** (new) and whenever
the running row's live state changes (new), in addition to after each row (today). The UI
re-reads the run (`RunnerService.Get`) only at row boundaries. Live-only changes patch the shown
run's `progress` directly from the event.

**Rationale**:
- `runEventPublisher.Progress` (`internal/integration/publisher/run_event.go`) already coalesces per
  run with `runProgressInterval = 100 ms`. The pending event is replaced by the latest, and
  `Finished` flushes it. That gives FR-026's "at most 10 updates per second" for free. Because
  each event carries the **whole** live snapshot of the running row, coalescing never loses a
  result: the latest snapshot holds everything.
- Today the store (`features/runner/store.ts` `applyProgress`) calls `refreshRun` on **every**
  functional progress event. At 10 live events per second, a 10,000-row run would re-read the
  whole run 10 times a second. Re-reading only when `completed`, `iteration`, `position`,
  `current_row`, `row_started_at` or `status` changed keeps reads at most twice per row, while `refreshRun` keeps its "one in
  flight plus one trailing" coalescing.

**Alternatives considered**:
- A separate `runner:row-step` event stream of deltas. Rejected: deltas must never be dropped, so
  they can't share the coalescing throttle. The UI would also have to replay them in order and
  re-sync after a missed event or a reload (FR-030). A snapshot is idempotent.
- Streaming the row's console through the global `console:entries` batches. Rejected: those
  entries carry no run/row tag, and the global console is off when the run disables logs.

## R2. Where Pending / Not run are computed

**Decision**: A pure domain function `entity.ListRunRows(run)` builds the ordered listing (per
iteration: executed rows with their result index, Not run rows, the Running row, Pending rows),
following FR-006/FR-007. The `RunnerService.Get` DTO returns it as `listing`. The UI renders it.
It only flips the one Running entry and ticks its elapsed time from the progress event.

**Rationale**: Constitution III ("Go owns all logic"). The jump/not-run rules are business rules,
so they belong in the domain with Go unit tests, and Godog can assert them through the binding.
The UI's existing `lib/results.ts` keeps only grouping, filtering and counting.

**Alternatives considered**: Deriving the listing in `lib/results.ts` from `planned` + `rows` +
`progress`. Rejected: business rules in the UI, and not reachable by Godog.

## R3. Planned-row snapshot and positions

**Decision**: `entity.Run` gains `Planned []RunPlannedRow`: per row its position (index in the
run's own `functionalRun.rows`), number, name, method, alias name and folder path. It is set in
the functional run starter from the same `rows` the executor runs. `RunRowResult` gains
`Position int`, the plan position of the executed row (`runIteration`'s `position`).
`RunProgress` gains `Position int` and `RowStartedAt time.Time`.

**Rationale**:
- The runner store's `plan.rows` is the **editable** plan and can change during a run. The
  executor runs `functionalRun.rows`, a snapshot taken at start. Only that snapshot is right.
- `RunRowResult` has `Index` (execution index) and `Iteration`, but no plan position, so a
  repeated row (backward jump) or a skipped row can't be placed without one.
- `NextRunPosition` already computes the next position. `runIteration` holds it in `position`, so
  publishing it costs nothing.

## R4. Persistence and exports

**Decision**:
- The stored run file (`internal/integration/persistence/model/run.go`) gains `planned`
  (`omitempty`), and each row gains `position` and `stopped_at` (both `omitempty`). `runVersion`
  stays 1, because old files read with empty `planned`, which FR-024 maps to today's view.
- Export: `encodeRunExport` (`persistence/export_file.go`) marshals the same `model.NewRun`. It
  will marshal `model.NewRun(run.Exported())`, where `entity.Run.Exported()` clears `Planned`
  and each row's `Position`/`StoppedAt`, so the JSON export stays byte-identical to today
  (FR-023). JUnit is built from executed rows only (`model.NewRunJunitSuites`), so it needs no
  change.
- The live fields of `RunProgress` (`Live`, `RowStartedAt`, `Position`) are **not** persisted.
  `model.RunProgress` stays as is. A finished run has no running row.
- MCP: the `runs get` tool returns the **same** `dto.Run` as `RunnerService.Get`
  (`controller/mcp_runs.go`: `dto.NewRun(*run)`), so additions to `dto.Run` would leak into MCP.
  To keep MCP output as today (FR-023):
  - `planned` and `listing` live on a binding-only wrapper `dto.RunnerRun`, which embeds
    `dto.Run` (JSON flattens the embedded fields). `RunnerService.Get` (`controller/runner.go`)
    returns it. MCP keeps `dto.Run`.
  - The additions inside nested shared DTOs (`RunRowResult.position`/`steps`,
    `RunProgress.position`/`row_started_at`/`live`) are `omitempty`.
  - The MCP controller maps `dto.NewRun(run.Exported())`. `Exported()` also clears
    `Progress.Position`/`RowStartedAt`/`Live`, so no new key reaches MCP, even for a run read
    mid-row.

## R5. Live `pm.test` results out of the sandbox

**Decision**: Add a test sink beside the console sink: `entity.ScriptContext.Tests`, a
`ScriptTestSink func(TestResult)`. In `shims/pm.js`, `pm.test` (and `pm.test.skip`) call a new
host function `host.test(json)` right after pushing to the `tests` array. `sandbox/pm.go`
implements it: it decodes the `ScriptSandboxTestResult`, normalizes it with `v8Message` and
forwards it to `scope.Tests`. A nil sink does nothing.

**Rationale**: Today tests reach Go only in `execution.effects()` at script end (`result.tests`
from `pmInternal.result`). Console lines already stream through `ScriptLogSink`
(`console_sink.go` `forward`), and the test sink mirrors that pattern. Legacy `tests[...]`
assignments are gathered in `legacy.js` at finish. They resolve when the step finishes (spec edge
case), reconciled from the finished `ScriptRun.Tests`.

**Alternatives considered**: Polling the JS `tests` array from Go on a timer. Rejected: it races
with the goja loop, which is single-threaded.

## R6. Static script scan

**Decision**: A new use case `usecase.ScanScript`
(`Scan(ctx, script entity.ScriptRef) entity.ScriptScan`), added to the existing
`adapter.ScriptRunnerWebservice`, implemented in `internal/integration/webservice/sandbox/script_scan.go`
with `github.com/dop251/goja/parser` + `goja/ast` (already a dependency through goja). The scan
walks the AST for `CallExpression`s whose callee is `pm.test`, `pm.test.skip` or `pm.sendRequest`
and records, in source order:
- for tests: a literal name when the first argument is a `StringLiteral` (or a template literal
  without expressions), else none;
- for sendRequest: the URL when the first argument is a `StringLiteral`; or method and URL when it
  is an `ObjectLiteral` with literal `url` (string, or object whose `raw` is a literal) and
  `method` (`GET` when missing); else none.

A parse error returns an empty scan. The script still runs, and its calls are appended live.

**Rationale**: An AST walk ignores comments and strings for free (FR-013) and handles every syntax
goja runs. goja is an outer boundary (constitution: goja via adapters), so it lives in
`webservice/sandbox`, behind a use case interface.

**Alternatives considered**: A regex over the source. Rejected: it matches `pm.test(` inside
comments and strings, and breaks on nested parentheses.

## R7. Observing steps during a send

**Decision**: An application-internal observer, `sendObserver`, is passed on `sendCall` and kept on
`sendRun` (nil for single sends, performance runs, and `depth > 0` nested runs). Its calls:

1. `planned(steps)`: from `send_core.go`, once `owners` are known. Steps =
   `CollectScriptChain(owners, PreRequest)` + the request + `CollectScriptChain(owners, PostResponse)`,
   each script with its `ScanScript` result.
2. `stepStarted(i)` / `stepFinished(i, scriptRun|requestErr)`: from `sendRun.runScripts` and
   `sendRun.execute`.
3. `testRecorded(i, test)`: wired into `ScriptContext.Tests` for that script.
4. `requestStarted(i, method, url)` / `requestFinished(i, status|error)`: from
   `sendRun.Send` (`send_run_nested.go`), with `r.caller` identifying the step.
5. `console(entry)`: the existing `collect` callback (`rowConsole.collect`).

The run executor's observer (`run_row.go`) applies each call to `entity.RunRowLive` through
`changeActiveRun.Change`, then calls `publishRunEvent.Progress`. All matching and state rules
(FR-012, FR-015, FR-016, the 500-line console cap) are `RunRowLive` methods in the domain.

**Rationale**: The send pipeline already threads `collect` this way, so one more callback-style
field on `sendCall`/`sendRun` follows the existing pattern. Keeping the rules in the domain makes
them unit-testable.

## R8. Stop point

**Decision**: When `runRow` sees `ctx.Err() != nil` after `pipeline.send` (today:
`result.Cancelled()`), it copies the step list of the active run's `Progress.Live` onto the result
as `RunRowResult.Steps`: per step its phase (`pre_request | request | post_response`), owner kind
and name, and state. The step that was Running is marked `stopped`, and the steps after it are
`not_run`. Checks and console are not copied, because the row's `Tests` and `Console` already hold
what was recorded. `Steps` is set **only** on a row cancelled mid-way. It is persisted with the
row (`steps`, `omitempty`), returned by `RunnerService.Get`, and stripped by `Run.Exported()`.
The UI's finished view of a Cancelled row lists these steps above today's tests and console
(FR-021).

**Rationale**: FR-021 needs the steps before the stop point with their states, and those exist
only in the live snapshot at that moment. Storing them for cancelled rows alone keeps the stored
file small, and leaves every other row exactly as today (FR-018).

## R9. Colours and tokens

**Decision**: Add `--status-running: var(--neon-cyan)` and
`--status-waiting: var(--color-text-muted)` to `frontend/src/shared/styles/tokens.css`. Running
uses a pulsing dot, using `@media (prefers-reduced-motion: reduce)` to stop the pulse. Pending
uses an outline dot. Not run uses a dash and a struck-through name. Every marker keeps its
`role="img"` with an `aria-label` from `OUTCOME_LABELS`/new `STATE_LABELS` (FR-010).

**Rationale**: `RunProgress.module.css` fills the bar and colours `.status` with `--neon-cyan`, and
`.status[data-status='paused']` uses `--neon-yellow`, so yellow is taken.

## R10. Auto-scroll

**Decision**: A hook `features/runner/hooks/use-follow-running-row.ts` keeps following while the
Running row's virtual item is within the scroll viewport, or the user hasn't scrolled since the
last follow. It calls `virtualizer.scrollToIndex(index, { align: 'auto' })` when the Running index
changes. A user scroll that moves the Running row out of view pauses following. The Running row
scrolling back into view resumes it (FR-008).
