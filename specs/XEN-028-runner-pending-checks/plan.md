# Implementation Plan: Runner results list pending library checks, with one look for running and finished rows

**Branch**: `xen-028` | **Date**: 2026-12-16 | **Spec**: [spec.md](spec.md)

## Summary

The script scan becomes a bounded follower: it goes through the syntax tree the way the script would
run, keeps what it knows about values, enters known functions and evaluated text, and lists each check
where it is reached. It gets the script's variable scopes, and runs again when a script starts. The
Runner colours requests by whether they were answered, and draws finished rows with the live lines.

## Technical Context

**Language/Version**: Go 1.27.5; TypeScript with React 19

**Primary Dependencies**: goja `parser`/`ast` (already used). No new dependency.

**Storage**: none changed

**Testing**: Godog BDD, Go unit tests, Vitest with Testing Library

**Target Platform**: macOS, Linux and Windows (Wails v3 webview)

**Project Type**: desktop app, Go backend and React frontend in one repository

**Performance Goals**: a 100 KB library is followed in under 100 ms

**Constraints**: no user code runs while listing; at most 500 checks and 400,000 visited nodes per script

**Scale/Scope**: one Go package, three entities, the send service, two frontend components

## Constitution Check

| Principle | Result |
|---|---|
| I. Local-first | Pass: one optional field in stored runs |
| II. Secrets never leak | Pass: known text is masked with the send's secrets before it enters the live row |
| III. Go owns all logic | Pass: Go follows scripts; the UI groups tests and colours lines |
| IV. Architecture skills are law | Pass: domain value object, existing use case and webservice adapters |
| V. BDD-first | Pass: red scenarios before code |
| VI. Postman parity | Pass: no scripting behaviour changes |
| VII. Cross-platform | Pass: plain DOM and CSS |

Re-checked after design: unchanged.

## Design

### Domain: `internal/domain/entity/`

- `known_text.go` (new): `KnownText`, text with unknown parts (see data-model.md).
- `scanned_call.go`: `Kind` and `Text KnownText`. `Name`, `Method`, `URL` and `Literal` go.
- `script_scan.go`: `WithSecretsMasked(mask)`.
- `run_check.go`: keeps the call's `Text`. The label is the text with "…", or the numbered one.
- `run_row_live.go`: `List(step, scan)` replaces a step's checks. `RecordTest` and `StartRequest`
  match exact, then fitting, then unnamed.

### Application: `internal/application/`

- `usecase/scan_script.go`: `Scan(ctx, script, scope entity.ScriptContext)`.
- `service/send_observer.go`: `planned` takes a function that makes the steps and a new
  `stepListed(step, scan func() entity.ScriptScan)`, so an unobserved send never scans.
- `service/send_run.go`: `plan` lists every script with the starting scopes; `runScripts` lists the
  script again as it starts. Both mask with the secrets of the send.
- `service/send_core.go`: calls `plan` once the run is built.
- `service/send_run_nested.go`: the request's URL is masked before it reaches the observer.

### Integration: `internal/integration/webservice/sandbox/`

- `script_calls.go` is replaced by:
  - `script_follower.go`: the follower, its limits, calls and the host functions it knows
    (`eval`, `pm.test`, `pm.sendRequest`, variable `get`, `replaceIn`, `String`);
  - `script_follower_statements.go`: statements, loops, branches, bindings;
  - `script_follower_expressions.go`: expressions and what they are worth;
  - `script_values.go`: known values (text, constant, function, object, list, host) and scopes.
- `script_scan.go`: `Scan` parses, follows and maps.

### Frontend: `frontend/src/features/runner/`

- `lib/finished-steps.ts` (new): the steps of a finished row from its tests, script errors and steps.
- `components/RunLiveSteps.tsx`: a failed check's error wraps. Console lines go to a shared
  `RunConsole` in `components/RunConsole.tsx` (new), which colours and adds the status.
- `components/RunResults.tsx`: a finished row uses `RunSteps` and `RunConsole`.
- `model.ts`, `app/layout/runner-slots.tsx`: the `tests` slot goes, nothing else uses it.

### BDD: `test/integration/features/runner/run_live_steps.feature`

New: `@library_pending` (US1 1 to 4), `@library_loop` (US1 5), `@library_refreshed` (US1 6),
`@library_masked` (US1 7). Changed by FR-002 and FR-007: `@defined_not_listed` (the library's checks
are listed when the script starts) and `@reached_listed` (order of execution). US2 and US3 are UI
only and locked by Vitest.

## Project Structure

Documentation: `specs/XEN-028-runner-pending-checks/`. Source files are the ones named above.

**Structure Decision**: existing layout, no new package or folder.

## Complexity Tracking

No violations.
