# Feature Specification: Runner live view lists only reachable checks and keeps the running step in view

**Feature Branch**: `xen-027`

**Created**: 2026-12-16

**Status**: Ready

**Input**: GitHub issue #49 (XEN-027), a follow-up to XEN-026 (Runner live view).

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Scripts that only define helpers do not list their checks (Priority: P1)

A user keeps a shared library in a folder's pre-request script. The script defines functions that
contain tests and requests, stores their source text in a variable and ends. Each request of the
folder evaluates that text and uses the library. While a row runs, the user expands it and wants to
see what is really going on. The folder step must not list checks it was never going to make.

**Why this priority**: today the folder step shows a long struck-through "Not run" list although
nothing was skipped, which reads as "my tests did not run".

**Independent Test**: Run a folder whose pre-request script only defines a function with tests and
requests and stores its text. Expand the running row: the folder step has no checks. The tests
appear under the step that evaluates the library.

**Acceptance Scenarios**:

1. **Given** a script that defines a function containing a test and a request, and only stores that
   function's text, **When** its step runs and ends, **Then** the step lists no checks and is Passed.
2. **Given** a later script of the same row that evaluates that text and calls the function,
   **When** the test is recorded, **Then** it appears under that later step, as Passed or Failed.
3. **Given** a script that defines a function containing a test and calls it, **When** the step has
   not run yet, **Then** the test is listed as Waiting.
4. **Given** a function called only from another function, **When** that other function is called,
   **Then** both functions' checks are listed. **When** neither is called, **Then** none is listed.
5. **Given** a function passed by name as a callback, **Then** its checks are listed.
6. **Given** a test inside an inline callback, an immediately invoked function, a loop or a
   condition, **Then** it is listed as today.

---

### User Story 2 - The running step stays in view (Priority: P1)

A user expands the running row of a request with many checks. The expanded area has a capped height
and scrolls inside. The user wants to see the step that is executing now without hunting for it.

**Why this priority**: the live view is useless when the live part is hidden below the visible area.

**Independent Test**: Expand a running row whose steps are taller than the expanded area and let it
advance: the executing step's current line is always visible. Scroll up: the area stays there.

**Acceptance Scenarios**:

1. **Given** an expanded running row taller than its area, **When** a step starts or a check changes,
   **Then** the current line is scrolled into view inside the area.
2. **Given** the user scrolled the area so that the current line is out of view, **When** the row
   advances, **Then** the area does not move.
3. **Given** the user scrolled back so that the current line is in view, **When** the row advances,
   **Then** the area follows again.

---

### User Story 3 - Not run checks collapse into one line (Priority: P2)

A user looks at a finished step with checks that did not happen, such as a test inside a condition
that did not fire. The user wants to see the checks that happened first and only know how many did not.

**Why this priority**: it is noise reduction. The information is correct today but too loud.

**Independent Test**: Expand a running row with a finished step that has two tests that passed and
three that never ran: the two are listed, followed by "3 not run", which opens to show the three.

**Acceptance Scenarios**:

1. **Given** a step with Passed and Not run checks, **Then** the Passed ones are listed and one line
   reads "N not run", closed.
2. **Given** that line, **When** the user activates it by mouse or keyboard, **Then** the Not run
   checks are listed below it. Activating it again hides them.
3. **Given** a step with no Not run checks, **Then** there is no such line.
4. **Given** a step that never ran (the request was skipped), **Then** its checks collapse the same way.

### Edge Cases

- A function is defined, not called, but run in a way the scan cannot see (an alias, a computed
  member name, evaluated text): its checks are appended when they happen, as Passed, Failed, Skipped,
  Running or Done. They are never lost.
- Two functions share a name: calling that name lists the checks of both.
- Functions that call each other in a cycle: each check is listed once.
- A method defined in an object and called as `object.method()` is matched by the method's name.
- Reading a function's text (`fn.toString()`, `String(fn)`, joining it to a string) is not calling it.
- A call in a variable's initial value (`var response = pm.sendRequest(...)`) is listed once.
- "Test #n" and "pm.sendRequest #n" number only the listed calls, from 1.
- The row finishes while the user reads the opened Not run list: the finished view replaces the live
  steps, as today.
- The running row has no executing step for an instant (between two steps): the area does not move.

## Requirements *(mandatory)*

### Functional Requirements

**Expected checks**

- **FR-001**: Before a script step runs, Xenon MUST list as expected only the `pm.test(...)`,
  `pm.test.skip(...)` and `pm.sendRequest(...)` calls that the script can reach. This narrows FR-013
  of XEN-026. Labels, order (source order), matching and masking are unchanged.
- **FR-002**: A call is reachable when it is in reached code. Reached code is the script's top level
  plus the body of every reached function:
  - an inline function (a function written as an argument, immediately invoked, returned, or in any
    other position that does not give it a name) is reached when the code around it is;
  - a named function (a function declaration, or a function assigned to a variable, an object
    property, a member, a class method or a class field) is reached when reached code calls it by that name, or
    passes it by that name as an argument. A class constructor and a function
    under a computed key count as inline.
- **FR-003**: A member call or argument (`library.check()`, `library.check.call(...)`) reaches the
  functions named by its last member name. `call`, `apply` and `bind` refer to the member before them. Members of the built-in `pm` and `console` objects
  (`pm.variables.get(...)`) reach nothing.
- **FR-004**: Reading a function's text (`toString`, `String(...)`, string concatenation) MUST NOT
  reach it.
- **FR-005**: A check that runs without having been listed MUST be appended to its step when it
  happens, as in XEN-026 FR-015. No executed check may be missing from the live view.

**Following the running step**

- **FR-006**: While a row runs and is expanded, its area MUST keep the current line in view. The
  current line is, in the Running step: the Running check if any, else the last one in the list
  that has already happened, else the step's own line. Only the expanded area scrolls for this, never the list.
- **FR-007**: When the user scrolls the area so that the current line is out of view, following MUST
  stop. Opening a "N not run" line that pushes the current line out of view counts as scrolling it
  away. Following MUST resume once the user scrolls the current line back into view. Collapsing and
  expanding the row again follows from the start.

**Not run checks**

- **FR-008**: The Not run checks of a step MUST be replaced by one line, "N not run", after the
  step's other checks. It is closed at first and opens and closes on activation, separately for each
  step. Opened, it lists the Not run checks in their order, shown as in XEN-026.
- **FR-009**: The line MUST be reachable and operable by keyboard and expose whether it is open to
  assistive technology.

### Key Entities

- **Expected check**: a reachable `pm.test` or `pm.sendRequest` of a script, listed before it runs.
- **Current line**: the line of the executing step that the expanded area keeps in view (FR-006).

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A script that only defines functions shows zero expected checks, however many tests and
  requests the functions contain.
- **SC-002**: Every check that runs appears in the live view under the step that ran it (100%).
- **SC-003**: With a step list at least three times taller than the expanded area, the current line
  is visible after every update, as long as the user has not scrolled away.
- **SC-004**: A finished step shows at most one line for its Not run checks until the user opens it.

## Assumptions

- Checks of evaluated source text cannot be listed beforehand. They appear as they run.
- Listing too little is better than listing too much: an unlisted check still appears when it runs,
  while a listed one that never runs reads as a problem.
- The change is display only. Outcomes, counts, stored runs, exports, MCP and row-level Not run rows
  stay as they are, and performance runs keep their view.
- The main results list keeps following the running row as in XEN-026.
