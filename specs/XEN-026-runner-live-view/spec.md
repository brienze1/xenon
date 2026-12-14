# Feature Specification: Runner live view

**Feature Branch**: `xen-026`

**Created**: 2026-12-14

**Status**: Draft

**Input**: User description: "XEN-026 Runner live view: show the running request and its live scripts/tests, with pending rows waiting" (GitHub issue #47)

## Context

While a functional collection or folder run is in progress, **Runner → Results** lists only the
rows that have already finished. The request executing right now and the requests still waiting
are not in the list. A row's tests and console lines appear only once the whole row finishes, so a
row whose scripts make several `pm.sendRequest` calls and `pm.test` checks looks frozen until the
last one is done. On a 21-request folder run the header reads "4 of 21 requests · 37 passed · 0
failed" while the list shows four green rows and nothing else.

This feature makes the whole run visible while it happens. Every planned row is listed from the
start with a live state. The running row can be expanded to watch its scripts, request, checks and
console lines as they happen.

## Clarifications

### Session 2026-12-14

Decided by the user (before `/speckit-specify`):

- Q: With N iterations, which rows show as Pending up front? → A: All iterations' rows up front,
  under their iteration headings (FR-001).
- Q: How do pending/running rows interact with the filter chips? → A: All counts every listed
  row; a new Pending chip shows Running + Pending rows (FR-025).
- Q: How do rows that never ran show? → A: As Not run, also when the stored run is reopened, and
  excluded from the summary and exports (FR-020–FR-024).

Settled from the code (no user decision needed):

- Q: Running colour, blue or yellow? → A: Cyan (`--neon-cyan`). `RunProgress.module.css` fills
  the progress bar and colours the "running" status with it, and `--neon-yellow` already means
  Paused there (FR-010).
- Q: Where do the planned rows come from, the runner's editable plan or the run? → A: The run's
  own row snapshot taken at start (`functionalRun.rows`). The runner's plan can be edited during a
  run, so it cannot be the source (FR-022, Assumptions).
- Q: If the Runner tab is closed and reopened (or Xenon's window reloads) mid-row, are the live
  steps lost? → A: No. Reading an in-progress run already returns the active run (XEN-022,
  FR-005 there), so the active run also carries the running row's start time and its live steps
  so far; the reopened view continues from them (FR-030).
- Q: Does the MCP `runs` tool change? → A: No. Its output stays executed rows only (FR-023),
  so AI clients see the same run shape as before.
- Q: Does an expanded Running row stay expanded when it finishes? → A: Yes. Expansion is kept per
  listed row, as today per result row, and it switches from the live steps to the finished view
  (FR-018).
- Q: What does the opened row detail show for the Running row before its response arrives? → A:
  The row's method and name with "Running…" in place of the request and response sections. Once
  the row finishes it shows today's detail (FR-009).

## User Scenarios & Testing *(mandatory)*

### User Story 1 - See every row of the run and which one is running (Priority: P1)

A user starts a functional run of a folder with 21 requests and 2 iterations. From the start, the
Results list shows all 42 rows under their "Iteration 1" and "Iteration 2" headings. Rows not yet
started are **Pending**. The row executing now is **Running**, with a ticking elapsed time. Finished
rows show their outcome as today. When a row finishes, the next one becomes Running. The user always
knows where the run is and how much is left.

**Why this priority**: This is the core complaint. Without it, a long run looks stuck and the user
cannot tell what is executing. It is the minimum viable slice.

**Independent Test**: Start a run against a slow target. Check that all planned rows are listed as
Pending before the first one finishes, that exactly one row is Running while a request executes,
and that each row turns into its finished outcome as it completes.

**Acceptance Scenarios**:

1. **Given** a folder of 3 requests and a run of 2 iterations, **When** the run starts, **Then** the
   Results list shows 6 rows under "Iteration 1" and "Iteration 2", the first one Running and the
   other 5 Pending.
2. **Given** a running run whose current request takes 3 seconds, **When** the user watches the
   Running row, **Then** its elapsed time increases while it runs and its marker shows the running
   state (cyan, pulsing, labelled "Running").
3. **Given** a row that has just finished, **When** the next row starts, **Then** the finished row
   shows its outcome (Passed, Failed, Skipped, Error or Cancelled) and the next row becomes Running.
4. **Given** the user has not scrolled the list, **When** the Running row moves below the visible
   area, **Then** the list scrolls to keep it in view.
5. **Given** the user has scrolled the list away from the Running row, **When** the next row
   starts, **Then** the list does not move. Auto-scroll resumes once the user scrolls the Running
   row back into view.
6. **Given** a paused run, **When** the user looks at the list, **Then** no row is Running, the row
   that will run next is Pending, and the header shows Paused as today.

---

### User Story 2 - Watch the running row's steps, checks and console live (Priority: P1)

A user expands the Running row. It lists the row's steps in execution order: each pre-request
script (collection, then folders, then the request's own), the request itself, then each
post-response script. Under each script step it lists the `pm.test` checks and `pm.sendRequest`
calls found in the script before it runs, each **Waiting**. As the script runs, each check turns
Running and then Passed or Failed, and each console line (including each `pm.sendRequest` request
line) appears as it is logged. A script that has done 5 of its 10 checks shows 5 finished, 1
running and 4 waiting.

**Why this priority**: The issue reports the frozen-looking long step as the second half of the same
problem. A row with many `pm.sendRequest` steps can take far longer than any single request.

**Independent Test**: Run a request whose post-response script calls `pm.sendRequest` three times
against a slow target and records a `pm.test` after each. Expand the row while it runs and check
that the checks resolve one by one, before the row finishes.

**Acceptance Scenarios**:

1. **Given** a request with a collection pre-request script, a folder pre-request script and its
   own post-response script, **When** the user expands its Running row, **Then** the steps are
   listed in order: collection pre-request, folder pre-request, request, post-response. Each is
   labelled with where it comes from.
2. **Given** a post-response script with `pm.test("status is 200", …)` and
   `pm.test("has id", …)`, **When** its row starts, **Then** both checks are listed by name under
   the post-response step as Waiting before the script runs.
3. **Given** a script running its third of ten checks, **When** the user looks at the step,
   **Then** two checks are Passed or Failed, one is Running and seven are Waiting.
4. **Given** a script that calls `pm.sendRequest` with a literal `"https://api.test/a"`, **When**
   the call completes, **Then** its line under the step shows Done, and the request
   line appears in the row's console, before the row finishes.
5. **Given** a check named with a variable (`pm.test(name, …)`), **When** the row starts, **Then**
   it is listed as "Test #n" (its position among the script's checks). Once it runs, it shows the
   real name it was recorded with.
6. **Given** a `pm.test` inside a loop that runs 5 times but appears once in the source, **When**
   the script runs, **Then** the first run fills the listed check and the 4 extra results are
   appended under the same step as they happen.
7. **Given** a `pm.test` inside an `if` branch that is not taken, **When** the script finishes,
   **Then** that check ends as **Not run** (muted, struck through), never as Failed.
8. **Given** a running row, **When** it finishes, **Then** its expansion shows the finished view
   of today (tests, script errors, console), with the same content a run without this feature
   would show.
9. **Given** a pre-request script that calls `pm.execution.skipRequest()`, **When** it runs,
   **Then** the request step and the post-response steps end as Not run and the row ends Skipped,
   as today.

---

### User Story 3 - See what never ran, now and later (Priority: P2)

A user stops a run after 4 of 21 rows. Rows 1–4 keep their outcomes. The row stopped mid-way is
Cancelled and shows the step it stopped at. Rows that never started show **Not run** (muted, struck
through), not Pending. Reopening this stored run days later shows the same list. Rows a
`setNextRequest` jump passed over in a finished iteration also show Not run.

**Why this priority**: It completes the live picture and keeps a stored run readable. The run is
still usable without it, so it ranks below the live states.

**Independent Test**: Stop a run part-way and check the remaining rows read Not run. Reload the
stored run and check the same rows still read Not run. Check the summary and both exports count
and contain only executed rows.

**Acceptance Scenarios**:

1. **Given** a run of 21 rows stopped while row 5 runs, **When** the run ends, **Then** rows 1–4
   keep their outcomes, row 5 is Cancelled, and rows 6–21 are Not run.
2. **Given** row 5 was stopped while its post-response script ran, **When** the user expands it,
   **Then** the pre-request steps and the request step keep their finished states, and the
   post-response step is marked as the one where the run stopped. Steps after it are Not run.
3. **Given** a stopped run with Not run rows, **When** the user reopens it from the runs list later
   (also after restarting Xenon), **Then** the Not run rows are listed as at the moment it stopped.
4. **Given** a stopped run with Not run rows, **When** the user looks at the summary or exports it
   to JSON or JUnit XML, **Then** the counts and exported rows cover executed rows only, exactly as
   before this feature.
5. **Given** an iteration where row 2 calls `pm.execution.setNextRequest` to jump to row 5,
   **When** that iteration ends, **Then** rows 3 and 4 of that iteration are Not run.
6. **Given** row 4 jumps back to row 2, **When** rows 2–4 run again, **Then** the repeated rows are
   listed in the order they ran, after the rows already executed in that iteration, and the
   iteration's Pending rows follow them.
7. **Given** a run stored before this feature, **When** the user opens it, **Then** it lists its
   executed rows exactly as today, with no Not run rows.

---

### User Story 4 - Filter a live run (Priority: P3)

While a run is in progress, the user filters the list. **All** shows every listed row (finished,
running, pending, not run). A new **Pending** chip shows the Running and Pending rows. **Passed**,
**Failed** and **Skipped** keep their meaning. The counts on the chips update as rows finish.

**Why this priority**: The chips already work for finished rows. This keeps them right for the new
states and adds a way to see what is left.

**Independent Test**: During a run, check the counts on each chip as rows finish, and that Pending
lists exactly the Running and Pending rows.

**Acceptance Scenarios**:

1. **Given** a run with 2 passed, 1 failed, 1 running and 6 pending rows, **When** the user looks at
   the chips, **Then** they read All 10, Passed 2, Failed 1, Skipped 0, Pending 7.
2. **Given** the Pending filter is active, **When** the Running row finishes, **Then** it leaves the
   Pending list and the count drops by one.
3. **Given** a stopped run with Not run rows, **When** the user picks All, **Then** the Not run rows
   are listed. **When** the user picks Pending, **Then** the list is empty ("No results match this
   filter."), since nothing is running or waiting any more.

---

### Edge Cases

- **Delay between rows**: while a configured delay before the next row is running, no row is
  Running. The next row stays Pending until it starts.
- **Paused**: no row is Running. Resuming starts the next Pending row.
- **Stop on error**: the run stops after the failing row. The rows after it are Not run.
- **Missing request**: a planned row whose request was deleted after planning fails immediately as
  today (Failed, with its error). It is Running only for that instant.
- **Unknown setNextRequest target**: the iteration ends with the existing warning. That iteration's
  remaining rows are Not run.
- **Script error**: a script that throws ends its step as Failed with the error, as today. Checks of
  that script not reached are Not run. Later steps run or not exactly as today.
- **Script not parsable by the scan**: the step is listed with no expected checks. All its checks
  are appended as they happen. The scan never stops a script from running.
- **Very large runs**: 10,000+ listed rows (planned rows × iterations) must stay scrollable without
  visible lag, as today's limit for result rows.
- **Very chatty scripts**: a script recording hundreds of checks or console lines per second must
  not freeze the UI. Live updates are batched. The live console of the Running row shows its 500
  most recent lines, with a "N earlier lines" note above them. Every line and result is still shown
  in the finished view once the row finishes.
- **`pm.execution.runRequest`**: a request run from a script with its own scripts counts as part of
  the calling script's step. Its own checks show in the finished view, as today, not as live
  checks.
- **Legacy `tests["name"] = …` assertions**: they are recorded when their script ends, so they
  resolve (or are appended) when the step finishes, not one by one.
- **Secrets**: check names, error messages and console lines shown live are masked exactly as the
  finished row masks them.
- **Workspace switch or close mid-run**: the run stops and is stored as Stopped, as today. Its
  unstarted rows are Not run.
- **Performance runs**: unchanged. They keep their aggregate view, with no row list, no live steps
  and no planned snapshot.
- **Iteration headings**: each iteration heading counts the rows listed under it (all states).

## Requirements *(mandatory)*

### Functional Requirements

**Live rows**

- **FR-001**: When a functional run starts, the Results list MUST show every planned row of every
  iteration, grouped under its iteration heading, before the first row finishes.
- **FR-002**: Each listed row MUST show one state:
  - **Pending**: not started. Muted outline marker, dimmed row.
  - **Running**: executing now. Cyan marker that pulses, and an elapsed time that ticks at least
    once per second.
  - **Passed**, **Failed**, **Skipped**, **Error**, **Cancelled**: finished, as today.
  - **Not run**: planned but never executed (run stopped, or passed over by a `setNextRequest`
    jump in an iteration that ended). Muted, struck-through name.
- **FR-003**: At most one row MUST be Running at any time. Exactly one row is Running while a
  request row executes. No row is Running while the run is paused, between rows (delay), or after
  it ends.
- **FR-004**: The row that starts MUST be shown as Running as soon as it starts, not only when it
  ends. Its elapsed time counts from the moment it started.
- **FR-005**: When a row finishes, it MUST take its finished outcome and data (status, time, size,
  tests, script errors, console) exactly as today.
- **FR-006**: Within an iteration, rows MUST be listed in the order they ran. A row passed over by a
  forward `setNextRequest` jump, and not run earlier in that iteration, is listed as **Not run** at
  the point the jump passed it, in plan order. After the executed rows come the Running row (if
  any), then the iteration's Pending rows: every planned row at or after the position where the
  iteration continues, in plan order, including rows that already ran earlier in the iteration and
  will run again after a backward jump. Iterations not started yet list all their planned rows as
  Pending. In a plain run with no jumps, this is plan order.
- **FR-007**: When an iteration ends, every planned row of that iteration not listed yet MUST be
  appended as Not run, in plan order. When the run ends (Completed, Stopped, Stopped on error),
  every row still Pending, in any iteration, MUST become Not run. A Not run row in the iteration
  still running becomes Pending again if a backward jump moves the iteration back to or before it.
- **FR-008**: The list MUST keep the Running row in view while the user has not scrolled away from
  it. Once the user scrolls so that the Running row is out of view, the list MUST stop following it
  until the Running row is in view again.
- **FR-009**: The Running row MUST be expandable, and its row detail openable, while it runs. The
  row detail of a Running row shows its method and name with "Running…" in place of the request
  and response sections. Once the row finishes, it shows today's detail.
- **FR-010**: Every row state MUST have a text label and a marker shape or icon besides its colour.
  Colour MUST NOT be the only signal. Running uses the cyan of the progress bar. Waiting and Not
  run use muted colours. Both get named styling tokens. The Running marker's pulse MUST stop when the
  user prefers reduced motion; the label and marker shape still tell the state. Live changes MUST
  NOT be announced by screen readers one by one (no live region over the list or the steps), so a
  chatty script cannot flood assistive technology. Every state label is readable on focus or
  hover of its marker, and the existing chevron button keeps expanding a row by keyboard.

**Live steps inside a row**

- **FR-011**: The expansion of a Running row MUST list the row's steps in execution order: each
  pre-request script in inheritance order (collection, then each folder down to the request, then
  the request's own), the request, then each post-response script in the same order. Each script
  step is labelled with its owner (collection, folder or request name) and phase.
- **FR-012**: Each step MUST show one state: **Waiting** (not reached), **Running**, **Passed**,
  **Failed**, or **Not run** (skipped by `pm.execution.skipRequest`, cut short by a script error,
  or never reached). A script step is Passed when it ends without a script error, else Failed. The
  request step is Passed when a response arrives, whatever its status code (a 500 is still
  Passed; the tests judge it), and Failed when the send ends without a response (a transport or
  request-signing error). A row cancelled mid-way also uses **Stopped** for the step that was running (FR-021).
- **FR-013**: Before a script step runs, Xenon MUST list the `pm.test(...)` and
  `pm.sendRequest(...)` calls found in the script's source as expected checks, in source order,
  each **Waiting**:
  - a `pm.test` with a string-literal name shows that name; otherwise "Test #n", where n is its
    position among the script's `pm.test` calls;
  - a `pm.sendRequest` whose request is a string-literal URL, or an object with literal `method` and
    `url`, shows the method and URL; otherwise "pm.sendRequest #n".
  The scan MUST ignore calls that appear only inside comments or string literals. It runs in the
  backend. The UI never parses script source. Labels show the literal exactly as written in the
  script, with `{{variables}}` unresolved. Script source is workspace content, not a secret, so
  the label needs no masking. The actual call's resolved URL is shown only once it runs, masked
  per FR-019.
- **FR-014**: As each `pm.test` is recorded, its line MUST turn Passed or Failed (with its error
  message), a `pm.test.skip` line MUST turn **Skipped**, and each `pm.sendRequest` line MUST turn
  Running when the call starts, then **Done** when a response arrives or **Failed** when it ends
  without one. These updates MUST appear while the script still runs, not only
  when the row finishes. A `pm.test` check runs in an instant, so while its step runs, the check
  shown as **Running** is the `pm.sendRequest` in flight, if any. Otherwise it is the first Waiting
  check after the last resolved one, the check the script is working toward.
- **FR-015**: Actual calls MUST be matched to the expected ones of their own script step:
  - a recorded `pm.test` matches the first unmatched expected test whose literal name equals its
    name; failing that, the first unmatched expected test with a non-literal name, in source
    order;
  - a started `pm.sendRequest` matches the first unmatched expected `pm.sendRequest` whose literal
    method and URL equal its own; failing that, the first unmatched non-literal one, in source
    order;
  - a call with no match is appended at the end of its step when it happens.
- **FR-016**: When a script step ends, every expected call it never made MUST become **Not run**,
  never Failed.
- **FR-017**: Console entries of a running row (script `console.*` lines, `pm.sendRequest` request
  lines, failed-test and script-error lines) MUST appear in the row's console as they are logged,
  in the order they were logged. The live console keeps the 500 most recent lines and counts the
  earlier ones ("N earlier lines"). The finished view shows all of them.
- **FR-018**: When a row finishes, its expansion MUST show the finished view (tests, script errors,
  console) from the finished row result. The live steps are replaced. No live-only state survives
  into the stored run, except the step list of a row cancelled mid-way (FR-021).
- **FR-019**: Live check names, error messages and console lines MUST be masked with the same
  secrets the finished row uses at that moment (vault secrets known at the start and secret values
  set so far in the run).

**Stop and persistence**

- **FR-020**: Stopping a run MUST end the running row as Cancelled (as today) and every unstarted row
  as Not run.
- **FR-021**: A row cancelled mid-way MUST store its step list as it stood when the run stopped:
  each step's phase, owner and state, with the step that was running marked as the stop point and
  the steps after it as Not run. Checks and console are not repeated there, because the row's
  tests and console already hold what was recorded. Its expansion MUST show these steps above
  today's tests, script errors and console. Other rows store no step list.
- **FR-022**: A stored functional run MUST keep a snapshot of its planned rows (per row: position,
  number, name, method, alias name and folder path). The number of iterations comes from the run's
  stored configuration, which already holds it. When the run is
  reopened, its Not run rows MUST be rebuilt from that snapshot and the executed rows.
- **FR-023**: Not run rows MUST NOT count in the run summary (total requests, tests, average
  response time) and MUST NOT appear in the JSON or JUnit XML export. The exported JSON keeps
  exactly today's shape and content. The MCP `runs` tool output MUST stay as today (executed rows
  only).
- **FR-024**: A run stored before this feature (no planned snapshot) MUST open exactly as today,
  listing only executed rows.

**Filters**

- **FR-025**: The filter chips MUST be **All**, **Passed**, **Failed**, **Skipped** and
  **Pending**, each with a count:
  - All: every listed row, in every state;
  - Passed, Failed, Skipped: as today (Failed covers failed, error and cancelled);
  - Pending: the Running and Pending rows.
  Not run rows count only in All.

**Performance and volume**

- **FR-026**: Live updates MUST be batched so that the UI receives at most 10 live updates per
  second per run. Each update carries the whole current state of the running row, so coalescing
  updates loses nothing. No step state or check result is dropped. The live console is the one
  bounded part (its 500 most recent lines, FR-017). The final state of the row reaches the UI
  within 100 ms after the row ends.
- **FR-027**: A list of at least 10,000 rows (planned rows × iterations) MUST scroll without
  visible lag, as today's limit for result rows. Only visible rows are rendered.
- **FR-028**: Performance runs MUST behave exactly as today: no planned rows, no live steps, no
  extra events.
- **FR-029**: Single sends (outside a run) MUST behave exactly as today. The script scan and live
  step updates are used only by functional runs.

**Reopening**

- **FR-030**: Reading an in-progress run (opening the Runner tab, switching back to it, or
  reloading the window during a run) MUST return the running row, its start time and its live
  steps and checks so far, so the view continues from where the run is.

### Key Entities

- **Planned run row**: a row the run means to execute: position, number, name, method, alias name
  and folder path. The functional run keeps an ordered list of them, taken when the run starts. The
  number of iterations comes from the run's configuration.
- **Live row state**: the state of a listed row: Pending, Running, Not run, or a finished outcome.
  Pending and Not run are derived from the planned rows, the executed rows and the position where
  the current iteration continues. Running is the row that has started and not finished.
- **Row step**: one execution step of a row: a pre-request script, the request, or a post-response
  script. It has an owner, a phase and a state.
- **Expected check**: a `pm.test` or `pm.sendRequest` call found in a script's source before it
  runs: kind, label (literal name, method + URL, or "Test #n" / "pm.sendRequest #n") and position.
- **Live check**: an expected check (or an appended one) with its state: Waiting, Running, Passed,
  Failed or Not run, and the error message of a failed test.
- **Stop point**: the step a cancelled row stopped at, marked in the step list stored with that
  row (phase, owner, state per step).

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: During a run, the user sees the request that is executing within 0.5 seconds of it
  starting, and the number of rows left, without waiting for any row to finish.
- **SC-002**: In a script with 10 checks spread over 10 seconds, each check's result is visible
  within 0.5 seconds of being recorded, not at the end of the row.
- **SC-003**: For a run of 21 rows × 2 iterations, all 42 rows are listed before the first row
  finishes.
- **SC-004**: A stopped run reopened later lists the same Not run rows it showed when it stopped,
  and its summary and exports equal those of the same run before this feature.
- **SC-005**: A run with 10,000 listed rows and a script recording 500 checks per second keeps the
  list scrolling and the window responsive, with every result shown once the row ends.
- **SC-006**: Every row and step state is identifiable without colour (by label or marker shape).

## Assumptions

- The planned rows are those of the run's own configuration at the moment it started (selection,
  order, aliases). Edits to the runner's plan during a run do not change the run's listed rows.
- With a data file, the number of iterations is the number of data rows, as today.
- The "Running" colour is cyan: the progress bar fill and the "running" status text already use
  the cyan token, and yellow already means Paused in the run header.
- `pm.test.skip(...)` checks resolve as skipped tests, shown as today's finished view shows a
  skipped test. The scan lists `pm.test.skip` calls like `pm.test` ones.
- A nested `pm.sendRequest` made from inside another `pm.sendRequest` callback is matched like any
  other call of the same script step.
- Stored run files keep `version` 1. The new fields are additive, and Xenon's run reader ignores
  unknown fields. An older Xenon reading a run stored by this version opens it as before
  (executed rows only), and this version reads older files per FR-024.
- The live steps are shown only for the Running row. Rows that already finished show today's
  finished view only.
