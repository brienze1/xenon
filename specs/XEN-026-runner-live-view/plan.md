# Implementation Plan: Runner live view

**Branch**: `xen-026` | **Date**: 2026-12-14 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `specs/XEN-026-runner-live-view/spec.md`

## Summary

While a functional run is in progress, Runner → Results lists every planned row of every iteration
(Pending, Running, finished, Not run). The Running row can be expanded to watch its scripts,
request, `pm.test` checks, `pm.sendRequest` calls and console lines live.

The technical approach (see [research.md](./research.md)):
- the run keeps a snapshot of its planned rows (`Run.Planned`, persisted);
- `RunProgress` gains the running row's position, its start time and a live snapshot
  (`RunRowLive`), all carried by the existing, already throttled, `runner:progress` event;
- the send pipeline reports steps, tests and nested requests to a run-only observer;
- the sandbox streams each `pm.test` through a new test sink;
- a goja-AST scan lists the expected checks before each script runs;
- a pure domain function builds the row listing that `RunnerService.Get` returns.

The UI renders the listing, applies live snapshots from the event, and re-reads the run only at
row boundaries.

## Technical Context

**Language/Version**: Go 1.26 (backend), TypeScript 5.9 + React 19.3 (frontend)

**Primary Dependencies**: Wails v3 (bindings/events), goja + `goja/parser`/`goja/ast` (sandbox and
scan), Zustand, `@tanstack/react-virtual`

**Storage**: Stored runs as JSON in Xenon's app-data folder (`persistence/run.go`, `model.Run`),
outside the workspace. Fields added, `version` stays 1.

**Testing**: Godog BDD (`test/integration/features/runner/`), Go unit tests (domain, sandbox scan),
Vitest (runner feature)

**Target Platform**: macOS, Windows, Linux desktop (Wails webview, WebKit on macOS)

**Project Type**: Desktop app (Go core + React UI)

**Performance Goals**: ≤ 10 live progress events per second per run (existing 100 ms throttle);
row start visible ≤ 0.5 s (SC-001); 10,000 listed rows scroll without visible lag (FR-027)

**Constraints**: JSON export, JUnit export and MCP `runs` output unchanged (FR-023); live console
capped at 500 lines; secrets masked identically live and finished (FR-019)

**Scale/Scope**: up to planned rows × iterations ≥ 10,000 listed rows; chatty scripts at 500
checks per second (SC-005)

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- [x] **I. Local-first**: stored runs stay in local app-data, and nothing is written to the
  workspace folder. Workspace isolation is unchanged (runs are already keyed by `localId`).
- [x] **II. Secrets**: live test names, errors and console lines are masked by `sendRun` with
  `r.mask(r.secretsOf(execution))` before the observer sees them (FR-019). The planned snapshot
  holds names, methods, alias names and folder paths only. No resolved URL, header or value.
- [x] **III. Go owns logic**: the listing (FR-006/007), matching (FR-015/016), the console cap
  and the cursor are domain functions. The JS scan runs in Go. React only renders and ticks a
  clock from `row_started_at`.
- [x] **IV. Architecture skills**: every file is placed below by layer (`architecture.md`,
  `entities.md`, `enums.md`, `usecases.md`, `services.md`, `webservices.md`, `publishers.md`,
  `persistence.md`, `models.md`, `dtos.md`, `controllers.md`; frontend `frontend-architecture`).
- [x] **V. BDD-first**: three new feature files (below) cover FR-001–FR-030. Only the HTTP
  target (delays via the existing "respond after" mock) and the app-data root are faked.
- [x] **VI. Postman parity**: Postman's runner also shows in-progress requests. `pm.*`
  semantics and script order are unchanged; the test sink only observes. PRD runner scope
  (results, filters, stored runs) is extended, not widened.
- [x] **VII. Cross-platform**: no OS-specific code. The pulse animation respects
  `prefers-reduced-motion`.

Re-check after Phase 1 design: all still ✅ (no violations, so Complexity Tracking stays empty).

## Project Structure

### Documentation (this feature)

```text
specs/XEN-026-runner-live-view/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/runner-live.md
├── checklists/
└── tasks.md            # /speckit-tasks
```

### Source Code (repository root)

**Domain** (`internal/domain/`): pure types and rules

```text
enums/runrowstate/value.go (+_test)        pending | running | not_run | executed
enums/runstepphase/value.go (+_test)       pre_request | request | post_response
enums/runstepstate/value.go (+_test)       waiting | running | passed | failed | not_run | stopped
enums/runcheckkind/value.go (+_test)       test | send_request
enums/runcheckstate/value.go (+_test)      waiting | running | passed | failed | skipped | done | not_run
enums/run_row_state.go, run_step_phase.go, run_step_state.go, run_check_kind.go, run_check_state.go (new type per file, like run_row_outcome.go)
entity/run.go                               + Planned, Exported(), Starting(row, position, iteration, at), Continue(position), ChangeLive(...)
entity/run_progress.go                      + Position, RowStartedAt, Live
entity/run_row_result.go                    + Position, Steps, CancelledAt(live)
entity/run_planned_row.go (new)             RunPlannedRow, NewRunPlannedRows
entity/run_listed_row.go (new)              RunListedRow, ListRunRows (FR-006/007/024)
entity/run_row_live.go (new)                RunRowLive and its transitions (FR-012–FR-017, cursor, 500 cap)
entity/run_row_step.go (new)                RunRowStep, NewRunRowSteps
entity/run_check.go (new)                   RunCheck, labels (FR-013)
entity/script_scan.go (new)                 ScriptScan, ScannedCall, ScriptScanned
entity/script_context.go                    + Tests ScriptTestSink
entity/script_test_sink.go (new)            type ScriptTestSink func(TestResult)
entity/*_test.go                            unit tests for ListRunRows, RunRowLive, NewRunRowSteps, Exported
```

**Application** (`internal/application/`): use-case contract and orchestration

```text
usecase/scan_script.go (new)               ScanScript interface
service/run_starter.go                     Run.Planned = NewRunPlannedRows(rows) for functional runs
service/run_functional.go                  Starting(row, position, …) + Progress publish at row start; Continue(next) after a row
service/run_row.go                         rowObserver (ChangeLive + Progress publish); CancelledAt(live) on stop; position on result
service/send_core.go                       sendCall.observe; planned(steps) after scriptOwners (ScanScript per script)
service/send_run.go                        stepStarted/stepFinished/skipRest around runScripts/send; Tests sink per script
service/send_run_nested.go                 requestStarted/requestFinished in Send (depth 0 only)
service/send_observer.go (new)             sendObserver interface (application-internal) + noop
service/send_pipeline.go                   + scanScript usecase.ScanScript field and constructor parameter
```


**Integration** (`internal/integration/`): adapters, sandbox, DTOs, models

```text
adapter/script_runner_webservice.go        + usecase.ScanScript
webservice/sandbox/script_scan.go (new)    goja/parser AST walk (R6) (+ script_scan_test.go, the table in contracts §5)
webservice/sandbox/pm.go / host.go         host.test → scope.Tests (normalized, ignored after finish)
webservice/sandbox/shims/pm.js             record() calls host.test(JSON.stringify(entry))
publisher/dto/run_progress.go              + position, row_started_at, live
publisher/dto/run_row_live.go (new)        live / step / check DTOs (+ console via existing ConsoleEntry DTO)
entrypoint/dto/run_progress.go             + position, row_started_at, live (omitempty)
entrypoint/dto/run_row_live.go (new)       same shapes for RunnerService.Get
entrypoint/dto/runner_run.go (new)         RunnerRun{Run (embedded); planned; listing}, returned by RunnerService.Get only
entrypoint/controller/runner.go            Get returns dto.NewRunnerRun(*run)
entrypoint/controller/mcp_runs.go          get maps dto.NewRun(run.Exported()) (MCP shape unchanged)
entrypoint/dto/run_planned_row.go (new)
entrypoint/dto/run_listed_row.go (new)
entrypoint/dto/run_row_result.go           + position, steps (omitempty)
persistence/model/run.go                   + planned (omitempty)
persistence/model/run_planned_row.go (new)
persistence/model/run_row_result.go        + position, steps (omitempty)
persistence/model/run_row_step.go (new)
persistence/export_file.go                 encodeRunExport marshals model.NewRun(run.Exported())
```

MCP shares `dto.Run` with the binding (research R4). The binding-only `RunnerRun` wrapper and
`Exported()` keep MCP output unchanged.

**Infrastructure** (`internal/infra/`)

```text
infra/dependency/… (send pipeline wiring)  pass the script runner webservice (internal/infra/dependency/integration/script_runner_webservice.go) as usecase.ScanScript into NewSendPipeline
```

No new binding: `RunnerService.Get` and `runner:progress` carry the additions.

**Frontend** (`frontend/src/`)

```text
shared/styles/tokens.css                   + --status-running, --status-waiting
platform/mappers/runner.ts (+test)         map planned, listing, row position/steps, progress.position/rowStartedAt/live
features/runner/model.ts                   ResultFilter + 'pending'
features/runner/lib/results.ts (+lib.test) resultItems/filterCounts from listing (fallback: rows), running override from progress, Pending chip
features/runner/lib/labels.ts              STATE_LABELS, STEP_STATE_LABELS, CHECK_STATE_LABELS
features/runner/store.ts (+test)           applyProgress: patch progress for live-only events; refreshRun only on row-boundary changes
features/runner/hooks/use-follow-running-row.ts (+test)   FR-008
features/runner/hooks/use-elapsed.ts (+test)              ticking elapsed from rowStartedAt (1 s)
features/runner/components/RunResults.tsx (+test, .module.css)   listed rows with states; Running row expandable
features/runner/components/RunLiveSteps.tsx (new, +test, .module.css)  steps → checks → live console (FR-011–FR-017)
features/runner/components/RunStoppedSteps.tsx (new, +test)      cancelled row's stored steps (FR-021)
features/runner/components/RunRowDetail.tsx (+test)              "Running…" placeholder (FR-009)
```

**BDD** (`test/integration/features/runner/`), tagged `@all @xen_026 @runner`:

| Feature file | Locks |
|---|---|
| `run_live_rows.feature` (`@run_live_rows`) | FR-001–FR-007, FR-020, FR-025 data (listing states incl. pending/running/not_run with jumps and stop-on-error), FR-026 (event spacing via the existing "emitted at most N ms apart" step), FR-028 (performance run has empty `planned`/`listing`, null `live`) |
| `run_live_steps.feature` (`@run_live_steps`) | FR-011–FR-019, FR-029, FR-030 (`runner:progress` carries `live.steps[…].checks[…]` states before `runner:finished`; scan labels; appended / not_run checks; skipRequest; masking of a secret in a test name; `RunnerService.Get` mid-row returns `live`; a single send emits no `runner:progress`) |
| `run_live_storage.feature` (`@run_live_storage`) | FR-021–FR-024 (stored `planned`, cancelled row `steps` with `stopped`; JSON export has no `planned`/`position`/`steps`; JUnit unchanged; MCP `runs` unchanged; a pre-XEN-026 stored file lists `rows` only with empty `listing`) |

These use the existing generic steps: `I call "RunnerService.…" with`, `the "…" requests to "…" respond
after Nms`, `a "runner:progress" event with the field … should have been emitted within N ms`,
`the last "…" event should contain the field …`, the response-field steps, the app-data file
steps and the MCP steps. One new generic step is added (T004):
`an? "…" event with the field "…" matching "…" should have been emitted within N ms`, a regex
sibling of the existing "equal to" event step, used for `progress.row_started_at`.

FR-008, FR-010 and FR-027 (UI-only: scrolling, markers, virtualization) are locked by Vitest in
`RunResults.test.tsx`, `use-follow-running-row.test.ts` and `RunLiveSteps.test.tsx`.

**Structure Decision**: Single repo, Clean Architecture backend + feature-sliced frontend, as
above.

## Complexity Tracking

No constitution violations.
