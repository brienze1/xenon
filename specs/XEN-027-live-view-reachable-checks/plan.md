# Implementation Plan: Runner live view lists only reachable checks and keeps the running step in view

**Branch**: `xen-027` | **Date**: 2026-12-16 | **Spec**: [spec.md](spec.md)

## Summary

The script scan walks the syntax tree from the top level and enters a named function only when reached
code calls it or passes it by name. The expanded running row scrolls its own area so the executing
line stays visible, and a step's Not run checks collapse into one line. Display only.

## Technical Context

**Language/Version**: Go 1.27.5; TypeScript with React 19

**Primary Dependencies**: goja `parser`/`ast` (already used by the scan). No new dependency.

**Storage**: none changed

**Testing**: Godog BDD (`test/integration`), Go unit tests, Vitest with Testing Library

**Target Platform**: macOS, Linux and Windows (Wails v3 webview)

**Project Type**: desktop app, Go backend and React frontend in one repository

**Performance Goals**: the scan stays linear in the size of the script: each function body is walked at most once

**Constraints**: the frontend never parses script source. Live events keep their shape and throttle.

**Scale/Scope**: one Go webservice file split in two, three frontend files, one hook

## Constitution Check

| Principle | Result |
|---|---|
| I. Local-first | Pass: no stored file changes |
| II. Secrets never leak | Pass: labels and masking unchanged |
| III. Go owns all logic | Pass: reachability is decided in Go; the UI only scrolls and folds |
| IV. Architecture skills are law | Pass: change stays in `integration/webservice/sandbox`, behind the existing adapter |
| V. BDD-first | Pass: red scenarios before code |
| VI. Postman parity | Pass: no scripting behaviour changes |
| VII. Cross-platform | Pass: plain DOM scrolling, works in WebKit and WebView2 |

Re-checked after design: unchanged.

## Design

### Backend: `internal/integration/webservice/sandbox/`

- `script_calls.go` (new): `scriptCalls`, the walker. It holds the calls found, the named functions
  not reached yet (by name) and the reached names.
  - Function declarations, and function or arrow literals bound by a variable, assignment, object
    property, class method or class field, are kept under their name. They are walked when that name
    is reached, or at once when it already was. A class `constructor` and a function under a
    computed key are walked in place.
  - Every other function literal is walked in place.
  - A call or `new` reaches its callee's last name and the names passed as its arguments. `call`,
    `apply` and `bind` use the member before. A callee rooted at `pm` or `console` reaches no name.
    Its arguments still do. `String(...)` reaches none of its arguments.
  - The parser's `DeclarationList` copies are not walked, so a call in a `var` initializer counts once.
- `script_scan.go`: `Scan` uses the walker. The per-call mapping is unchanged.

### Frontend: `frontend/src/features/runner/`

- `lib/live-steps.ts` (new): `currentLine(steps)` gives the step and check (or the step line) of FR-006.
- `hooks/use-follow-current-line.ts` (new): takes the live state and returns the area's ref and a
  `sync` handler. After every live update, while following, it scrolls the area by the least amount
  that shows the element marked `data-current`. `sync` (scroll, or a Not run line toggled) sets
  following to whether that element is in view.
- `components/RunLiveSteps.tsx`: marks the current line, and renders a step's Not run checks through
  a `NotRunChecks` disclosure (button with `aria-expanded`).
- `components/RunResults.tsx`: `ListedRow` renders a `RunningExpansion` that uses the hook.

### BDD

`test/integration/features/runner/run_live_steps.feature`: `@defined_not_listed` (US1 scenarios 1, 2)
and `@reached_listed` (US1 scenarios 3 to 6). US2 and US3 are UI-only and are locked by Vitest.

## Project Structure

Documentation: `specs/XEN-027-live-view-reachable-checks/` (spec, plan, research, data-model,
contracts, quickstart, tasks, checklists). Source files are the ones named above.

**Structure Decision**: existing layout, no new package or folder.

## Complexity Tracking

No violations.
