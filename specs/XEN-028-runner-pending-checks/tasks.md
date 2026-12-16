# Tasks: Runner results list pending library checks, with one look for running and finished rows

**Input**: `specs/XEN-028-runner-pending-checks/` (spec, plan, research, data-model, contracts, quickstart)

**Tests**: required (constitution V). Each story's tests are red before its code.

## Phase 1: Setup

- [x] T001 Fetch `origin/main` and work on branch `xen-028`

## Phase 2: Foundational

No blocking prerequisites: the live events, DTOs and components exist since XEN-026.

## Phase 3: User Story 1 - Pending checks of a library (P1)

**Goal**: FR-001 to FR-009. **Independent test**: `make bdd TAG=@run_live_steps`.

- [x] T002 [US1] Add red scenarios `@library_pending`, `@library_loop`, `@library_refreshed`, `@library_masked`, and update `@defined_not_listed` and `@reached_listed`, in `test/integration/features/runner/run_live_steps.feature`
- [x] T003 [P] [US1] Add red tests for `KnownText` in `internal/domain/entity/known_text_test.go` and for matching and `List` in `internal/domain/entity/run_row_live_test.go`
- [x] T004 [P] [US1] Add red cases to `internal/integration/webservice/sandbox/script_scan_test.go`: every row of `contracts/live-steps.md`, the spec's edge cases, the 500-check, 50-element and work limits, and a 100 KB library under 100 ms
- [x] T005 [US1] Implement `internal/domain/entity/known_text.go` and use it in `scanned_call.go`, `script_scan.go`, `run_check.go` and `run_row_live.go`
- [x] T006 [US1] Implement the follower in `internal/integration/webservice/sandbox/` (`script_follower.go`, `script_follower_statements.go`, `script_follower_expressions.go`, `script_values.go`), use it in `script_scan.go` and remove `script_calls.go`
- [x] T007 [US1] Pass the script's scope through `internal/application/usecase/scan_script.go`, and list at row start and at each script's start in `internal/application/service/` (`send_core.go`, `send_run.go`, `send_observer.go`, `run_row_observer.go`), masked
- [x] T008 [US1] Mask the URL given to the observer in `internal/application/service/send_run_nested.go`

## Phase 4: User Story 2 - Expected refusals are not red (P1)

**Goal**: FR-010, FR-011. **Independent test**: the component tests.

- [x] T009 [US2] Add red tests in `frontend/src/features/runner/components/RunResults.test.tsx`: a 409 is neutral with its status, no response is red, script errors and warnings keep their colour, running and finished
- [x] T010 [US2] Implement `frontend/src/features/runner/components/RunConsole.tsx` and use it in `RunLiveSteps.tsx` and `RunResults.tsx`

## Phase 5: User Story 3 - One look (P1)

**Goal**: FR-012 to FR-015. **Independent test**: the lib and component tests.

- [x] T011 [P] [US3] Add red tests in `frontend/src/features/runner/lib/finished-steps.test.ts`: grouping by script, failed script, request step states, stopped rows, shared labels
- [x] T012 [US3] Add red tests in `frontend/src/features/runner/components/RunResults.test.tsx`: lines, full error, "No tests", a stopped row listed once
- [x] T013 [US3] Implement `frontend/src/features/runner/lib/finished-steps.ts`, use `RunSteps` for finished rows in `RunResults.tsx`, wrap errors in `RunLiveSteps.module.css`, and remove the `tests` slot from `model.ts` and `frontend/src/app/layout/runner-slots.tsx`

## Phase 6: Polish

- [x] T014 Check a running and a finished row by eye and save screenshots in `specs/XEN-028-runner-pending-checks/screenshots/`
- [x] T015 Run `make sort-imports`, the refactor pass over the diff, the full `make bdd`, `npm run check` and `make validate`

## Dependencies

- T002 to T004 before T005, then T006, then T007. T008 is independent.
- T009 before T010. T011 and T012 before T013. T013 uses T010.
- Parallel: T003, T004 and T011.

## Implementation Strategy

US1 answers the user's main question. US2 and US3 follow in the same pull request.
