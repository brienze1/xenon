# Contract: Runner live view (XEN-026)

Additions only. Every existing field keeps its name, type and meaning. Times use the existing
run time layout `2006-01-02T15:04:05.000Z` (UTC), and an unset time is `""`.

## 1. `RunProgress` JSON (shared shape)

The same additions apply to `entrypoint/dto/run_progress.go` (inside `RunnerService.Get` → `progress`)
and `publisher/dto/run_progress.go` (inside the `runner:progress` event → `progress`).

```jsonc
{
  // existing: metrics, current_name, current_row, iteration, completed, planned,
  //           tests_passed, tests_failed, elapsed_ms
  "position": 4,                               // plan position: running row, or where the iteration continues
  "row_started_at": "2026-12-14T21:07:03.120Z", // "" when no row is running
  "live": {                                    // null when no row is running
    "steps": [
      {
        "phase": "pre_request",                // pre_request | request | post_response
        "owner_kind": "collection",            // collection | folder | request | "" (request step)
        "owner_name": "Shop",
        "state": "passed",                     // waiting | running | passed | failed | not_run | stopped
        "checks": [
          {
            "kind": "test",                    // test | send_request
            "label": "status is 200",          // literal name, "Test #n", "GET https://…", "pm.sendRequest #n"
            "state": "passed",                 // waiting | running | passed | failed | skipped | done | not_run
            "error": "",                       // failed test's message, masked
            "expected": true                   // false when appended (not found by the scan)
          }
        ]
      }
    ],
    "console": [ /* ConsoleEntry, same shape as a row's `console` entries */ ],
    "earlier_console": 0                       // lines dropped from `console` (keeps the last 500)
  }
}
```

`runner:progress` is emitted (throttled per run to one per 100 ms, latest wins, flushed before
`runner:finished`) when:
- a row starts (new),
- the running row's live state changes (new): step started/finished, test recorded,
  `pm.sendRequest` started/finished, console line,
- a row is recorded, or the status changes (today).

Performance runs: `position` 0, `row_started_at` `""`, `live` null, emitted as today.

## 2. `RunnerService.Get` → `RunnerRun` JSON (the `Run` fields, plus `planned` and `listing`)

`RunnerRun` embeds `Run`, so its JSON is today's `Run` object with two more top-level keys.
Inside the shared nested objects, the new keys (`rows[].position`, `rows[].steps`,
`progress.position`, `progress.row_started_at`, `progress.live`) are **omitted when empty or
zero**: a missing key means 0 / `""` / `[]` / `null`. The UI mapper applies those defaults.
`runner:progress` (publisher DTO, §1) always sends them.

```jsonc
{
  // existing fields unchanged
  "planned": [                                 // [] for performance runs and runs stored before XEN-026
    { "position": 0, "number": 1, "name": "Login", "method": "POST", "alias_name": "", "folder_path": ["Auth"] }
  ],
  "listing": [                                 // [] when planned is []; the UI then lists `rows` as today
    { "iteration": 0, "position": 0, "state": "executed", "result_index": 0,
      "name": "Login", "method": "POST", "alias_name": "", "folder_path": ["Auth"] },
    { "iteration": 0, "position": 1, "state": "running",  "result_index": -1, "…": "…" },
    { "iteration": 0, "position": 2, "state": "pending",  "result_index": -1, "…": "…" },
    { "iteration": 1, "position": 0, "state": "pending",  "result_index": -1, "…": "…" }
  ],
  "rows": [
    {
      // existing row fields unchanged
      "position": 1,                           // new (omitempty): plan position of the executed row
      "steps": [ /* … */ ]                     // new (omitempty): only on a row cancelled mid-way (FR-021)
    }
  ]
}
```

`state` ∈ `pending | running | not_run | executed`. `result_index` indexes `rows` when
`executed`, else `-1`.

A cancelled row's `steps` use the step shape above, with `checks: []`. The running step is
`stopped`, and later steps are `not_run`.

## 3. Unchanged outward contracts (FR-023)

- **JSON export** (`RunnerService.Export`, format `json`): byte-for-byte the same shape as before
  XEN-026. No `planned`, no row `position`, no row `steps`.
- **JUnit XML export**: unchanged (executed rows only).
- **MCP `runs`** tool (`controller/mcp_runs.go`): unchanged. It maps `dto.NewRun(run.Exported())`,
  so it has no `planned`, `listing`, `steps`, `position`, `row_started_at` or `live` key, also for
  an active run read mid-row.
- **`runner:finished`**: unchanged.

## 4. Stored run file (`app-data/…/runs/<target>/<run>.json`, `model.Run`)

```jsonc
{
  // existing fields unchanged, "version": 1
  "planned": [ { "position": 0, "number": 1, "name": "Login", "method": "POST", "alias_name": "", "folder_path": ["Auth"] } ], // omitempty
  "rows": [ { /* existing */ "position": 0, "steps": [ /* only cancelled-mid-way rows */ ] } ]     // both omitempty
}
```

`progress` keeps today's stored fields only (no `position`, `row_started_at` or `live`). A file
without `planned` reads as a run with no planned snapshot (FR-024).

## 5. Script sandbox (internal boundary, `webservice/sandbox`)

- **Host function** `host.test(json)`: called by `shims/pm.js` from `Postman`'s `record`
  function (so once per recorded `pm.test` / `pm.test.skip`, including async tests when their
  `done` fires), right after the result is pushed to `tests`. `json` is one
  `ScriptSandboxTestResult` (`{name, index, passed, skipped, async, error}`, the same element
  shape as `result().tests`). Go converts it with `ToEntity`, normalizes `ErrorMessage` with
  `v8Message` (as `normalizedTests` does) and calls
  `ScriptContext.Tests` when it is not nil. Calls after the execution finished are ignored, as
  `log` does.
- **Use case** `usecase.ScanScript`:
  `Scan(ctx context.Context, script entity.ScriptRef) entity.ScriptScan`. It never fails. It
  returns an empty scan on a parse error or empty text. It is implemented by the existing
  script runner webservice (`adapter.ScriptRunnerWebservice` embeds it).

Scan examples (Go unit tests in `sandbox/script_scan_test.go`):

| Source | Calls (in order) |
|---|---|
| `pm.test("ok", fn)` | test, name `ok`, literal |
| `pm.test(name, fn)` | test, non-literal |
| `` pm.test(`a`, fn) `` | test, name `a`, literal |
| `` pm.test(`a ${x}`, fn) `` | test, non-literal |
| `pm.test.skip("later", fn)` | test, name `later`, literal |
| `pm.sendRequest("https://x/a", cb)` | send_request, GET `https://x/a`, literal |
| `pm.sendRequest({url: "https://x/b", method: "POST"}, cb)` | send_request, POST `https://x/b`, literal |
| `pm.sendRequest(req, cb)` | send_request, non-literal |
| `// pm.test("c", fn)` and `"pm.test('d')"` | none |
| `for (…) { pm.test("e", fn) }` | test `e` once |
| `if (x) { pm.test("f", fn) }` | test `f` |
| `pm.test(` (syntax error) | none |
