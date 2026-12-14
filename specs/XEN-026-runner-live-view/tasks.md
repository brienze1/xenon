---

description: "Task list for XEN-026 Runner live view"
---

# Tasks: Runner live view

**Input**: Design documents from `specs/XEN-026-runner-live-view/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/runner-live.md, quickstart.md

**Tests**: MANDATORY (constitution V, BDD-first). Each story starts with its Godog scenarios,
proven red, then Go unit tests and Vitest tests beside the code.

**Organization**: Grouped by user story (spec.md: US1 P1, US2 P1, US3 P2, US4 P3).

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies on incomplete tasks)
- **[Story]**: US1–US4 from spec.md

Paths are repo-relative. Backend follows `.claude/skills/` (architecture.md and per-concern
skills). Frontend follows `.claude/skills/frontend-architecture/`. Run `make sort-imports` after each
batch of Go changes.

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Red BDD features for every story, written before any product code.

- [x] T001 [P] Write `test/integration/features/runner/run_live_rows.feature` (`@all @xen_026 @runner @run_live_rows`) with the scenarios in plan.md's BDD table. They cover: listing of 3 requests × 2 iterations right after `RunnerService.Start` against a target that responds after 1500ms (1 running + 5 pending); `runner:progress` with `progress.row_started_at` set and `progress.position` equal to "0" before the first `progress.completed` "1"; rows turning `executed` in order; a forward `pm.execution.setNextRequest` jump (row 3 and 4 `not_run` at the jump point); a backward jump (repeated rows listed in execution order, then pending); stop-on-error (the rest `not_run`); Stop (running `cancelled`, the rest `not_run`); the "runner:progress events … at most 100 ms apart" spacing, also for a row whose post-response script records 500 `pm.test`s in a loop (SC-005, FR-026), with the last `runner:progress` before `runner:finished` holding all 500 checks; a performance run with `planned` = [], `listing` = [] and `progress.live` null. Use only existing generic steps.
- [x] T002 [P] Write `test/integration/features/runner/run_live_steps.feature` (`@all @xen_026 @runner @run_live_steps`). It covers: collection + folder pre-request + post-response scripts → `progress.live.steps` phases/owners in order; scanned checks listed `waiting` with labels (literal name, `Test #2`, `GET {{base}}/slow`, `pm.sendRequest #1`) before the request responds; a post-response script doing 3 `pm.sendRequest` to a 500ms route each followed by `pm.test`, where a `runner:progress` event shows the first check `passed` before `runner:finished`; a looped test appended (`expected` false); a test in an untaken `if` ending `not_run`; `pm.execution.skipRequest` → request + post steps `not_run`; a secret vault value used in a test name appears masked in `progress.live`; `RunnerService.Get` mid-row returns `progress.live` with the steps so far (FR-030); a single send (`RequestService.Send`) emits no `runner:progress` event.
- [x] T003 [P] Write `test/integration/features/runner/run_live_storage.feature` (`@all @xen_026 @runner @run_live_storage`). It covers: the stored run file in app-data holds `planned` and the cancelled row's `steps` (with one `stopped`) after Stop during the post-response script; `RunnerService.Get` on the stored run returns the same `listing` (not_run rows) after the active run is released; `RunnerService.Export` JSON has no `planned`, `listing`, `position` or `steps` keys and equals today's shape; JUnit has one `<testsuite>` per executed row only; the MCP `runs` tool output has no `planned`/`listing`/`live`; a stored run file written without `planned` (fixture in `test/integration/resources/`) returns `listing` = [] and its `rows` unchanged.
- [x] T004 Add the generic step `an? "([^"]*)" event with the field "([^"]*)" matching "([^"]*)" should have been emitted within (\d+) ms` (regex match on the stringified field, same polling as `anEventWithTheFieldEqualToShouldHaveBeenEmittedWithin`) in `test/integration/steps/then_event_steps_test.go`. Use it in T001 for `progress.row_started_at` matching `^\d{4}-`. Then run `make bdd TAG=@xen_026` and confirm every new scenario fails (red) on the missing fields/behaviour, not on step or syntax errors

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Enums, the planned snapshot and row positions, which every story builds on.

- [x] T005 [P] Add enum types `RunRowState`, `RunStepPhase`, `RunStepState`, `RunCheckKind`, `RunCheckState` in `internal/domain/enums/run_row_state.go`, `run_step_phase.go`, `run_step_state.go`, `run_check_kind.go`, `run_check_state.go` (one type per file, like `run_row_outcome.go`)
- [x] T006 [P] Add value packages with `Get…` parsers and `_test.go` tables: `internal/domain/enums/runrowstate/`, `runstepphase/`, `runstepstate/`, `runcheckkind/`, `runcheckstate/` (values per data-model.md; `unknown` fallback like `runrowoutcome`)
- [x] T007 Add `RunPlannedRow` + `NewRunPlannedRows(rows []RunPlanRow)` (alias name from `Aliases` by `AliasID`, empty for Default; `Position` = index) in `internal/domain/entity/run_planned_row.go` with `run_planned_row_test.go`
- [x] T008 Add `Run.Planned`; `RunProgress.Position`, `RowStartedAt`; `RunRowResult.Position`; change `NewRunRowResult(index, iteration, position, row)`; change `Run.Starting(row, position, iteration, at)` (sets Position and RowStartedAt); add `Run.Continue(position)`; make `Record` clear `RowStartedAt`. Files: `internal/domain/entity/run.go`, `run_progress.go`, `run_row_result.go`, updating existing tests in the same package
- [x] T009 Set `Run.Planned = NewRunPlannedRows(rows)` for functional runs where the run is created in `internal/application/service/run_starter.go`. Pass `position` into `runRow`/`NewRunRowResult` and call `active.Continue(next)` after `NextRunPosition` (0 at each iteration start) in `internal/application/service/run_functional.go` and `run_row.go`

**Checkpoint**: `go test ./internal/domain/... ./internal/application/...` green. Existing BDD runner features still green.

---

## Phase 3: User Story 1 - See every row of the run and which one is running (Priority: P1) 🎯 MVP

**Goal**: All planned rows of all iterations listed from the start, with exactly one Running row and ticking time.

**Independent Test**: `run_live_rows.feature` scenarios for listing/running/executed; Vitest on the Results list.

### Backend

- [x] T010 [US1] Add `RunListedRow` and `ListRunRows(run Run)` implementing data-model.md's 5-step algorithm (FR-006/FR-007/FR-024: `nil` when `Planned` is empty) in `internal/domain/entity/run_listed_row.go`. Add table tests in `run_listed_row_test.go`: plain, running, paused/between rows, forward jump, backward jump, unknown target, stop-on-error, stopped, 2 iterations, pre-XEN-026 run
- [x] T011 [US1] Publish progress when a row starts: after `e.change(… active.Starting(row, position, iteration, now) …)` call `e.publishRunEvent.Progress` with the changed run (log a warning on error, like the row-end publish) in `internal/application/service/run_functional.go`
- [x] T012 [P] [US1] Add `position` and `row_started_at` (run time layout, `""` when zero) to `internal/integration/publisher/dto/run_progress.go` (always sent) and to `internal/integration/entrypoint/dto/run_progress.go` (`omitempty`, so the MCP shape is unchanged; research R4)
- [x] T013 [P] [US1] Add `RunPlannedRow` and `RunListedRow` DTOs in `internal/integration/entrypoint/dto/run_planned_row.go` and `run_listed_row.go`. Add the binding-only wrapper `RunnerRun` (embeds `Run`, plus `planned` and `listing` from `entity.ListRunRows`, `[]` when nil) in `internal/integration/entrypoint/dto/runner_run.go`, returned by `Get` in `internal/integration/entrypoint/controller/runner.go` (and the binding's return type in `internal/infra/server/binding/runner.go`). Add `position` (`omitempty`) to `internal/integration/entrypoint/dto/run_row_result.go`. `dto.Run` itself gets no new top-level field
- [x] T014 [P] [US1] Persist `planned` and the row `position` (`omitempty`) in `internal/integration/persistence/model/run.go`, new `model/run_planned_row.go` and `model/run_row_result.go`, with round-trip tests in `internal/integration/persistence/run_test.go`

### Frontend

- [x] T015 [P] [US1] Add `--status-running: var(--neon-cyan)` and `--status-waiting: var(--color-text-muted)` in `frontend/src/shared/styles/tokens.css`
- [x] T016 [US1] Map `planned`, `listing`, row `position`, `progress.position` and `progress.rowStartedAt` in `frontend/src/platform/mappers/runner.ts` defaulting omitted keys to `[]` / 0 / `''` / `null` (contracts §2), after `make bindings` regenerates the `RunnerService.Get` return type (+ `runner.test.ts`)
- [x] T017 [US1] Make `resultItems` build items from `run.listing` (falling back to `run.rows` when empty), with a row item carrying its state and its `RunRowResult` when executed, plus the Running override from `progress` in `frontend/src/features/runner/lib/results.ts` (+ `lib.test.ts`). Iteration heading counts include every listed state
- [x] T018 [US1] Add `STATE_LABELS` (Pending, Running, Not run) in `frontend/src/features/runner/lib/labels.ts`
- [x] T019 [US1] Add `use-elapsed.ts` (re-renders each second from `rowStartedAt`, stops when cleared) in `frontend/src/features/runner/hooks/` (+ test)
- [x] T020 [US1] Render listed rows in `frontend/src/features/runner/components/RunResults.tsx` and `.module.css`: Pending (outline dot, dimmed), Running (cyan pulsing dot with `prefers-reduced-motion` fallback, ticking elapsed in the time column), finished as today. Each marker is `role="img"` with an `aria-label` (FR-010). Key rows by `iteration-position-resultIndex`. Update `RunResults.test.tsx`, including a case with 10,000 listed rows that asserts only the visible window renders (FR-027)
- [x] T021 [US1] Add `use-follow-running-row.ts` (FR-008: `scrollToIndex` on Running index change while following; pause when the user scrolls the Running row out of view; resume when it is back in view) in `frontend/src/features/runner/hooks/` (+ test). Use it in `RunResults.tsx`
- [x] T022 [US1] In `applyProgress` in `frontend/src/features/runner/store.ts`, call `refreshRun` only when `completed`, `iteration`, `position`, `currentRow`, `rowStartedAt` or `status` changed versus the shown run's progress. Otherwise patch `run.progress` only. Add `store.test.ts` cases for both paths
- [x] T023 [US1] Show "Running…" in place of the request/response sections for the Running row (FR-009) in `frontend/src/features/runner/components/RunRowDetail.tsx` (+ test). Make the Running row openable from `RunResults.tsx`

**Checkpoint**: US1 scenarios in `run_live_rows.feature` green. Vitest green.

---

## Phase 4: User Story 2 - Watch the running row's steps, checks and console live (Priority: P1)

**Goal**: The expanded Running row shows steps → checks → console updating live.

**Independent Test**: `run_live_steps.feature`; Go unit tests for the scan and `RunRowLive`; Vitest on `RunLiveSteps`.

### Backend: domain

- [x] T024 [P] [US2] Add `ScriptScan`, `ScannedCall` and `ScriptScanned` in `internal/domain/entity/script_scan.go`
- [x] T025 [P] [US2] Add `RunCheck` with label rules (FR-013: literal name / `Test #n`; `METHOD url` / `pm.sendRequest #n`, n counted per kind from 1) in `internal/domain/entity/run_check.go` (+ test)
- [x] T026 [US2] Add `RunRowStep` and `NewRunRowSteps(pre, post []ScriptScanned)` (pre scripts, one `request` step, post scripts; checks from scans, all `waiting`, `Expected=true`) in `internal/domain/entity/run_row_step.go` (+ test)
- [x] T027 [US2] Add `RunRowLive` with `Plan`, `StartStep`, `FinishStep(i, failed, tests)` (reconciles the final tests; the rest `not_run`), `SkipRest(from)`, `RecordTest` (FR-015 test matching; passed/failed/skipped), `StartRequest`/`FinishRequest` (FR-015 request matching, returns the check index), the cursor rule (FR-014), `Log` (500 cap + `EarlierConsole`) and `StoppedSteps` in `internal/domain/entity/run_row_live.go`. Add table tests in `run_row_live_test.go` covering the spec's US2 scenarios 2–7, the cap, and a load case of 5,000 `RecordTest` + 5,000 `Log` calls that keeps every test and the last 500 lines (SC-005)
- [x] T028 [US2] Add `RunProgress.Live *RunRowLive` and `Run.ChangeLive(func(*RunRowLive))` (no-op when no row runs). `Starting` sets `Live = &RunRowLive{}` and `Record` clears it. Files: `internal/domain/entity/run_progress.go`, `run.go`
- [x] T029 [P] [US2] Add `ScriptTestSink` in `internal/domain/entity/script_test_sink.go` and the `Tests` field in `internal/domain/entity/script_context.go`

### Backend: sandbox and scan

- [x] T030 [P] [US2] Add use case `ScanScript` (`Scan(ctx, script entity.ScriptRef) entity.ScriptScan`) in `internal/application/usecase/scan_script.go` and embed it in `internal/integration/adapter/script_runner_webservice.go`
- [x] T031 [US2] Implement the scan with `github.com/dop251/goja/parser` + `goja/ast` following decision R6 (scan rules) in `internal/integration/webservice/sandbox/script_scan.go`. Add `script_scan_test.go` with every row of contracts §5's table
- [x] T032 [US2] Stream tests: in `internal/integration/webservice/sandbox/shims/pm.js`, `record()` calls `host.test(JSON.stringify(entry))` after `tests.push`. Register `"test": e.test` beside `"log": e.log` in the host map in `internal/integration/webservice/sandbox/host.go`, implemented in `pm.go`: decode `dto.ScriptSandboxTestResult`, `ToEntity()`, `v8Message` on the error, call `e.scope.Tests` when not nil, and ignore it when `e.finished`. Add a `pm_test.go` case asserting the sink receives each test in order before `Run` returns

### Backend: application wiring

- [x] T033 [US2] Add the application-internal `sendObserver` interface (`planned`, `stepStarted`, `stepFinished`, `skipRest`, `testRecorded`, `requestStarted`, `requestFinished`) plus a no-op implementation in `internal/application/service/send_observer.go`
- [x] T034 [US2] Add the `scanScript usecase.ScanScript` field and `newSendPipeline` parameter in `internal/application/service/send_pipeline.go`. Thread a `scanScript usecase.ScanScript` constructor parameter through both callers, `internal/application/service/send_request.go` and `run_starter.go`. In `internal/infra/dependency/application/send_request.go` and `start_run.go`, pass the same script runner webservice instance already passed as `runScript` (it implements `ScanScript` after T030)
- [x] T035 [US2] In `internal/application/service/send_core.go`, add `observe sendObserver` to `sendCall`. After `scriptOwners`, build `NewRunRowSteps` from `CollectScriptChain(owners, PreRequest/PostResponse)` scanned with `p.scanScript`, call `observe.planned` only when the observer is set, and put the observer on `sendRun`
- [x] T036 [US2] In `internal/application/service/send_run.go`, call `stepStarted`/`stepFinished` around each script in `runScripts` and around `send` in `execute`. Call `skipRest` when `run.StopsSend()` or when `ShouldSend()` is false. Set `ScriptContext.Tests` to a sink that masks the test (`WithSecretsMasked(r.mask(r.secretsOf(execution)))`) and calls `testRecorded`. All of this applies only when `r.depth == 0` and an observer is set
- [x] T037 [US2] In `internal/application/service/send_run_nested.go` `Send`, call `requestStarted(step of r.caller, method, url)` before the HTTP send and `requestFinished` after, only at depth 0 with an observer
- [x] T038 [US2] In `internal/application/service/run_row.go`, add a `rowObserver` implementing `sendObserver`. Each call does `e.change(… active.ChangeLive(…) …)` and then `e.publishRunEvent.Progress`. `rowConsole.collect` also logs into the live console. Pass it as `sendCall.observe` for functional runs only (`!run.config.IsPerformance()`)
- [x] T039 [P] [US2] Add live DTOs (`live`, `steps`, `checks`, `console` via the existing console entry DTO, `earlier_console`) in `internal/integration/publisher/dto/run_row_live.go` and `internal/integration/entrypoint/dto/run_row_live.go`, and the `live` field in both `run_progress.go` DTOs (publisher: null when nil; entrypoint: `omitempty`)

### Frontend

- [x] T040 [US2] Map `progress.live` (steps, checks, console, earlierConsole) in `frontend/src/platform/mappers/runner.ts` (+ test)
- [x] T041 [US2] Add `STEP_STATE_LABELS` and `CHECK_STATE_LABELS` in `frontend/src/features/runner/lib/labels.ts`
- [x] T042 [US2] Add `RunLiveSteps.tsx` + `.module.css` in `frontend/src/features/runner/components/`: steps (owner + phase label, state marker + label), checks under each step (waiting / running / passed / failed / skipped / done / not run struck through), then the live console with an "N earlier lines" note. Use the colour tokens from T015. No `aria-live` region over the steps or the list (FR-010). Add `RunLiveSteps.test.tsx` covering 5 of 10 → 5 finished, 1 running, 4 waiting, and asserting no live region
- [x] T043 [US2] Show `RunLiveSteps` from `progress.live` in the expansion of the Running row in `frontend/src/features/runner/components/RunResults.tsx`. When the row is recorded, the same expanded row switches to today's finished view (FR-018). Update `RunResults.test.tsx`

**Checkpoint**: `run_live_steps.feature` green. Scan and `RunRowLive` unit tests green. Vitest green.

---

## Phase 5: User Story 3 - See what never ran, now and later (Priority: P2)

**Goal**: Not run rows on stop/jumps, persisted. Cancelled row keeps its steps. Exports unchanged.

**Independent Test**: `run_live_storage.feature` and the stop/jump scenarios of `run_live_rows.feature`.

- [x] T044 [US3] Add `RunRowResult.Steps` and `CancelledAt(live *RunRowLive)` (`Steps = live.StoppedSteps()`, outcome cancelled) in `internal/domain/entity/run_row_result.go` (+ test)
- [x] T045 [US3] On `err != nil && ctx.Err() != nil` in `internal/application/service/run_row.go`, read the active run's `Progress.Live` and return `result.CancelledAt(live)` instead of `result.Cancelled()`
- [x] T046 [US3] Add `Run.Exported()` (clears `Planned`, each row's `Position`/`Steps`, and `Progress.Position`/`RowStartedAt`/`Live`) in `internal/domain/entity/run.go` (+ test). Use `model.NewRun(run.Exported())` in `encodeRunExport` in `internal/integration/persistence/export_file.go`, and `dto.NewRun(run.Exported())` in `get` of `internal/integration/entrypoint/controller/mcp_runs.go`, so MCP output is unchanged (FR-023). Add a `run_export_test.go` case asserting the JSON has no `planned`/`position`/`steps` keys
- [x] T047 [P] [US3] Persist row `steps` (`omitempty`) in `internal/integration/persistence/model/run_row_result.go` and new `model/run_row_step.go`. Return them in `internal/integration/entrypoint/dto/run_row_result.go` (`omitempty`)
- [x] T048 [US3] Render Not run rows (dash marker, struck-through name, muted) in `frontend/src/features/runner/components/RunResults.tsx` + `.module.css`. Map row `steps` in `frontend/src/platform/mappers/runner.ts`
- [x] T049 [US3] Add `RunStoppedSteps.tsx` (stored steps with "Stopped here" on the `stopped` step and later steps Not run) in `frontend/src/features/runner/components/` (+ test), shown above the tests in a Cancelled row's expansion in `RunResults.tsx` — done as the shared `RunSteps` (in `RunLiveSteps.tsx`, `checks={false}`) instead of a separate file

**Checkpoint**: `run_live_storage.feature` and all `run_live_rows.feature` scenarios green.

---

## Phase 6: User Story 4 - Filter a live run (Priority: P3)

**Goal**: All counts every listed row. New Pending chip = Running + Pending.

**Independent Test**: Vitest on `lib/results.ts` and `RunResults.test.tsx` chip counts.

- [x] T050 [US4] Add `'pending'` to `ResultFilter` in `frontend/src/features/runner/model.ts`. Add `{ filter: 'pending', label: 'Pending' }` to `RESULT_FILTERS`, and make `matchesFilter`/`filterCounts` handle listed states (All = every state; Passed/Failed/Skipped only executed rows by outcome; Pending = running + pending; Not run only in All) in `frontend/src/features/runner/lib/results.ts` (+ `lib.test.ts` with spec US4 scenario 1 counts)
- [x] T051 [US4] Update `RunResults.test.tsx` for US4 scenarios 2–3 (Running row leaves Pending when it finishes; stopped run → Pending shows "No results match this filter.") in `frontend/src/features/runner/components/RunResults.test.tsx`

---

## Phase 7: Polish & Cross-Cutting Concerns

- [x] T052 Run `make sort-imports`, then `make bdd` (full suite: new and every pre-existing feature) and keep it green
- [x] T053 [P] Run the frontend gate `cd frontend && npm run check` (lint + typecheck + Vitest)
- [x] T054 By-eye run per `specs/XEN-026-runner-live-view/quickstart.md` (scratchpad Vite harness + Playwright per the by-eye-ui-harness memory, real data shapes), and save the expanded live-row screenshot for the PR
- [x] T055 Run `/refactor-diff` until clean, then `make validate`

---

## Dependencies & Execution Order

- **Phase 1** (T001–T004): first. T001–T003 in parallel, then T004.
- **Phase 2** (T005–T009): after Phase 1. Blocks every story.
- **US1** (Phase 3): after Phase 2. The MVP.
- **US2** (Phase 4): after Phase 2. Its backend (T024–T039) is independent of US1. Its frontend
  (T040–T043) needs T016/T017/T020 (US1's listing and Running row).
- **US3** (Phase 5): needs T010 (listing) and T027/T028 (`RunRowLive`, for `CancelledAt`).
- **US4** (Phase 6): needs T017 (listing-based items).
- **Polish**: last.

Within stories: domain → application → integration DTO/model → frontend mapper → lib → components.

## Parallel Opportunities

- T001, T002, T003 (three feature files).
- T005 and T006 (enum files) next to T007.
- US1: T012, T013, T014, T015 (different files) after T010/T011.
- US2: T024, T025, T029, T030 together. T039 alongside T031–T038.
- US2 backend can proceed in parallel with US1 frontend.

```text
# US2 domain kick-off together:
T024 script_scan.go · T025 run_check.go · T029 script_test_sink.go · T030 scan_script.go
```

## Implementation Strategy

1. Phases 1–2, then **US1** → demoable MVP: the whole run listed with a live Running row.
2. **US2**: live steps (the frozen-step complaint).
3. **US3**: Not run + persistence + unchanged exports.
4. **US4**: Pending chip.
5. Polish: full suite, by-eye screenshot, refactor-diff, `make validate`.
