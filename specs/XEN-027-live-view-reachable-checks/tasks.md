# Tasks: Runner live view lists only reachable checks and keeps the running step in view

**Input**: `specs/XEN-027-live-view-reachable-checks/` (spec, plan, research, data-model, contracts, quickstart)

**Tests**: required (constitution V). Each story's tests are red before its code.

## Phase 1: Setup

- [ ] T001 Fetch `origin/main` and work on branch `xen-027`

## Phase 2: Foundational

No blocking prerequisites: the live events, DTOs and components exist since XEN-026.

## Phase 3: User Story 1 - Reachable checks only (P1)

**Goal**: FR-001 to FR-005. **Independent test**: `make bdd TAG=@run_live_steps`.

- [ ] T002 [US1] Add red scenarios `@defined_not_listed` and `@reached_listed` in `test/integration/features/runner/run_live_steps.feature`
- [ ] T003 [P] [US1] Add red cases to `internal/integration/webservice/sandbox/script_scan_test.go`: every row of `contracts/live-steps.md`, cycles, shared names, `call`/`apply`/`bind`, `String(fn)`, `pm.variables.get` against a helper named `get`, class methods and constructor, a function defined after its call
- [ ] T004 [US1] Implement the walker in `internal/integration/webservice/sandbox/script_calls.go`
- [ ] T005 [US1] Use it in `internal/integration/webservice/sandbox/script_scan.go` and remove `collectCalls`

## Phase 4: User Story 2 - Running step in view (P1)

**Goal**: FR-006, FR-007. **Independent test**: the hook and component tests.

- [ ] T006 [P] [US2] Add red tests for `currentLine` in `frontend/src/features/runner/lib/live-steps.test.ts`
- [ ] T007 [P] [US2] Add red tests in `frontend/src/features/runner/hooks/use-follow-current-line.test.tsx`: follows up and down, leaves a visible line alone, stops when scrolled away, resumes, never scrolls an ancestor
- [ ] T008 [US2] Implement `frontend/src/features/runner/lib/live-steps.ts`
- [ ] T009 [US2] Implement `frontend/src/features/runner/hooks/use-follow-current-line.ts`
- [ ] T010 [US2] Mark the current line in `frontend/src/features/runner/components/RunLiveSteps.tsx` and follow it from a `RunningExpansion` in `frontend/src/features/runner/components/RunResults.tsx`

## Phase 5: User Story 3 - Not run checks fold (P2)

**Goal**: FR-008, FR-009. **Independent test**: the component tests.

- [ ] T011 [US3] Add red tests in `frontend/src/features/runner/components/RunResults.test.tsx`: folded count, opening and closing by keyboard, separate state per step, no line without Not run checks, skipped step
- [ ] T012 [US3] Add the `NotRunChecks` disclosure in `frontend/src/features/runner/components/RunLiveSteps.tsx` and `RunLiveSteps.module.css`, calling the follow hook's `sync` after it toggles

## Phase 6: Polish

- [ ] T013 Check the running row by eye with a list taller than the area, and save a screenshot in `specs/XEN-027-live-view-reachable-checks/screenshots/`
- [ ] T014 Run `make sort-imports`, the refactor pass over the diff, the full `make bdd`, `npm run check` and `make validate`

## Dependencies

- T002 and T003 before T004, then T005. T006 before T008, T007 before T009, both before T010.
- T011 before T012. T012 uses the hook of T009. US1 is independent of US2 and US3.
- Parallel: T003, T006 and T007.

## Implementation Strategy

US1 alone removes the misleading list and is the MVP. US2 and US3 follow in the same pull request.
