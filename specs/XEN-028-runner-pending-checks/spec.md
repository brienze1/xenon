# Feature Specification: Runner results list pending library checks, with one look for running and finished rows

**Feature Branch**: `xen-028`

**Created**: 2026-12-16

**Status**: Ready

**Input**: GitHub issue #51 (XEN-028), a follow-up to XEN-026 and XEN-027.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - See what is still to run when the tests live in a library (Priority: P1)

A user keeps the steps of a long flow in a library, stored as text in a variable. Each request's
script evaluates that variable and calls one function of the library. While the row runs, the user
expands it to see what has run, what is running and what is still to come.

**Why this priority**: today only what already ran is shown, so the live view cannot answer "what is left?".

**Independent Test**: Store a library in a collection variable, and run a request whose script
evaluates it and calls a function with three tests, the first after a slow request. Expand the row
while the slow request runs: the three tests are listed as Waiting, by name and in order.

**Acceptance Scenarios**:

1. **Given** a script that evaluates a variable and calls a function of it, **When** the row starts,
   **Then** the checks that function reaches are listed as Waiting under that script.
2. **Given** a library with functions the script does not call, **Then** their checks are not listed.
3. **Given** a helper that makes a test from a name it receives, called with two names, **Then** two
   Waiting tests are listed with those names.
4. **Given** a test name partly made of unknown values, **Then** its known parts are listed with "…"
   in place of the rest. **When** it runs, **Then** that line takes the real name and result.
5. **Given** a loop over a list written in the script, **Then** its checks are listed once per element.
6. **Given** an earlier script of the same row that stores or replaces the library, **When** the
   script that evaluates it starts, **Then** its checks are listed from the new text.
7. **Given** a listed name that contains a secret value, **Then** the value is masked.

---

### User Story 2 - An expected refusal does not look like a failure (Priority: P1)

A user tests that an API refuses a bad call. The API answers 409, the test passes, and the user
opens the row. Nothing in it should look failed.

**Why this priority**: red lines next to passed tests make a good run look broken.

**Independent Test**: Run a request whose script sends a request answered with 409 and a passing
test. Expand the row, running and finished: the request line is neutral and shows 409.

**Acceptance Scenarios**:

1. **Given** a request answered with any status, **Then** its console line in the Runner is neutral
   and ends with that status code.
2. **Given** a request with no response (refused connection, timeout), **Then** its line is red.
3. **Given** a script's own error or warning line, **Then** it keeps its colour.
4. **Given** the Console panel, **Then** it shows the same entries exactly as before.

---

### User Story 3 - A row looks the same while it runs and after (Priority: P1)

A user watches an expanded row finish. Its tests should stay where they were and look the same.

**Why this priority**: the change from dots to a PASS table reads as two different features.

**Independent Test**: Expand a running row and let it finish: each test keeps its script heading,
dot, name and state word.

**Acceptance Scenarios**:

1. **Given** a finished row, **When** expanded, **Then** its tests are listed under the script they
   came from, each with a dot, its name and "Passed", "Failed" or "Skipped".
2. **Given** a failed test, **Then** its error is shown on its line, in full, wrapping if needed.
3. **Given** a finished row with no tests, **Then** it says "No tests".
4. **Given** a row stopped mid-way, **Then** its steps are listed once, each with its tests.
5. **Given** a stored run made by an earlier version, **Then** it is shown the same way.

### Edge Cases

- The variable does not exist, is disabled, or is not valid script text: nothing is listed from it.
- The variable is read through an alias (`const cv = pm.collectionVariables; eval(cv.get("lib"))`): it is found.
- A library evaluates another library, or itself: each is followed, a repeat inside itself is not.
- The library gives itself a global name (`globalThis.lib = …`, `var lib = …`) or is the value of the
  evaluated text (`const lib = eval("(" + pm.globals.get("lib") + ")")`): both are followed.
- Two objects have a function of the same name: the one actually called is followed. When the owner
  is unknown, every function of that name is, as in XEN-027.
- Branches: the checks of both sides of a condition are listed, and those that did not run end as Not
  run. When the condition compares values known beforehand, only the side it takes is listed.
- A listed check runs more often than listed (polling, a list built at run time): the extra ones are added as they run.
- The text is huge or calls itself without end: listing stops at its limit and keeps what it found.
- Two tests of a finished row come from different scripts with the same label: they share one heading.

## Requirements *(mandatory)*

### Functional Requirements

**Pending checks**

- **FR-001**: When listing a script's checks, Xenon MUST follow text evaluated with `eval` when that
  text is known: written in the script, or read by a literal name with `pm.variables`,
  `pm.collectionVariables`, `pm.environment`, `pm.globals` (`get`), or joined from such parts.
  Values and precedence are the ones the script sees.
- **FR-002**: Xenon MUST list a check once for each call that reaches it, in the order the script
  makes them. A function under call is not entered again from within itself. This replaces "once, in
  source order" of XEN-027 FR-001. When the function called is known, exactly that one is followed, a
  function that is returned or kept in an object counts when it is called, and a function given to a
  call counts as called. When the function called is not known, every function
  of that name is followed, as in XEN-027 FR-003. An unknown value given to a call reaches nothing.
- **FR-003**: The name of a test, and the method and URL of a request, MUST use what is known at the
  call: literals, parameters, constants, object members and values returned by functions of the script.
- **FR-004**: A partly known name or URL MUST show its known parts with "…" for each unknown one. A
  name or URL with no known part keeps "Test #n" or "pm.sendRequest #n".
- **FR-005**: A check that runs MUST resolve the first waiting one with exactly its name (or method
  and URL), else the first whose known parts fit, else the first with no known part, else be added.
  It then shows its real name. `{{name}}` in a listed URL shows the variable's value, "…" if unknown.
- **FR-006**: A loop over a list written in the script MUST be followed once per element, up to 50.
  Any other loop is followed once.
- **FR-007**: The list MUST be made when the row starts and again when each script starts, with the
  values at that moment.
- **FR-008**: Listed text MUST be masked like the rest of the live view.
- **FR-009**: Listing MUST be bounded: at most 500 checks per script and a fixed amount of work. It
  MUST never run the user's code, send anything, or change the result of a run.

**Request lines**

- **FR-010**: In the Runner's expanded rows, running and finished, a console line of a request MUST
  be red only when no response came back. An answered one is neutral and ends with its status code.
  A stored run keeps each answer's status for this. A line stored before that has none: it is neutral, without a code.
- **FR-011**: The Console panel and its filters MUST NOT change, nor what exports and MCP show.

**One look**

- **FR-012**: A finished row MUST list its tests as the live view does: the script as a step with its
  state, and under it each test with dot, name, state, and error when failed. A step is Failed when
  its script ended in an error, else Passed. The request is a step too: Passed when it was answered,
  Failed when not, Not run when it was never sent. A script with neither tests nor errors is not listed.
- **FR-013**: A stopped row MUST show its steps once, with the tests recorded under each.
- **FR-014**: A finished row with no tests MUST say "No tests" after its steps.
- **FR-015**: The request pane's Test Results tab MUST NOT change.

### Key Entities

- **Known text**: text of which some parts are known before the script runs and others are not.
- **Expected check**: a check listed before it runs, named by known text.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: For a script that evaluates a library and calls one function of it, every check outside
  run-time loops is listed as Waiting before the first one runs.
- **SC-002**: No executed check is missing from the live view (100%).
- **SC-003**: Listing a 100 KB library takes under 100 ms.
- **SC-004**: A row whose tests all passed and whose requests were all answered shows no red.
- **SC-005**: When a row finishes, a test's dot, name and state word are unchanged.

## Assumptions

- Showing a condition's both sides is right: what is possible is listed, what did not happen folds into "N not run".
- The requests a script sent are not stored as checks. A finished row shows them in its console lines, as today.
- Exports and MCP stay as they are. A stored run gains only the optional status of its request lines.
