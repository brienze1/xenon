#language: en
#utf-8

@all @xen_026 @runner @run_live_storage
Feature: A stored run keeps its planned rows and where a stopped row stopped, while its exports stay as they were
  A functional run is stored with a snapshot of its planned rows ("planned"), so reopening it lists
  the rows that never ran as "not_run". A row cancelled mid-way stores its steps as they stood when
  the run stopped: the running step is "stopped" and the later ones "not_run". None of this reaches
  the JSON or JUnit export, which keep their shape. A run stored before this feature (no "planned")
  opens exactly as before, with an empty listing.

  Background:
    Given the workspace "Acme" exists
    And the "api" variable is set to the mocked api url
    And the "live" variable is set to "01JR0000000000000000000050"
    And the "s" variable is set to "01JR0000000000000000000055"
    And the "t" variable is set to "01JR0000000000000000000056"
    And the workspace file "acme/workspace.yaml" contains
      """
      xenon: 1
      kind: workspace
      id: 01JR0000000000000000000000
      name: Acme
      order:
        - live
      """
    And the workspace file "acme/collections/live/collection.yaml" contains
      """
      xenon: 1
      kind: collection
      id: {{live}}
      name: Live
      order:
        - s.yaml
        - t.yaml
      scripts:
        preRequest: console.log("live pre")
        postResponse: |
          pm.sendRequest("{{api}}/slow", function () {});
      """
    And the workspace file "acme/collections/live/s.yaml" contains
      """
      xenon: 1
      kind: request
      id: {{s}}
      name: S
      method: GET
      url: "{{api}}/s"
      scripts:
        postResponse: pm.test("s ok", function () {});
      """
    And the workspace file "acme/collections/live/t.yaml" contains
      """
      xenon: 1
      kind: request
      id: {{t}}
      name: T
      method: GET
      url: "{{api}}/t"
      """
    And the "GET" requests to "/slow" respond after 3000ms

  @stopped_mid_row
  Scenario: A run stopped inside a script stores its planned rows and the cancelled row's steps
    When I call "RunnerService.Start" with
      """
      { "local_id": "{{Acme.local_id}}", "item_id": "{{live}}", "config": { "type": "functional", "rows": [{ "request_id": "{{s}}", "alias_id": "", "selected": true }, { "request_id": "{{t}}", "alias_id": "", "selected": true }], "functional": { "iterations": 1, "data_file": "", "delay_ms": 0, "persist_responses": false, "disable_logs": false, "stop_on_error": false, "keep_variable_values": true, "skip_stored_cookies": false, "save_cookies": false }, "environment_id": "" } }
      """
    Then the call should succeed
    And I save the response field "id" as "run"
    When I wait 500 ms
    And I call "RunnerService.Stop" with
      """
      { "local_id": "{{Acme.local_id}}", "run_id": "{{run}}" }
      """
    Then the call should succeed
    And a "runner:finished" event with the field "run_id" equal to "{{run}}" should have been emitted within 2000 ms
    And the app data file "workspaces/{{Acme.local_id}}/runs/{{live}}/{{run}}.json" should contain the field "planned" array length equal to 2
    And the app data file "workspaces/{{Acme.local_id}}/runs/{{live}}/{{run}}.json" should contain the field "planned.0.name" equal to "S"
    And the app data file "workspaces/{{Acme.local_id}}/runs/{{live}}/{{run}}.json" should contain the field "planned.1.name" equal to "T"
    And the app data file "workspaces/{{Acme.local_id}}/runs/{{live}}/{{run}}.json" should contain the field "planned.1.position" equal to "1"
    And the app data file "workspaces/{{Acme.local_id}}/runs/{{live}}/{{run}}.json" should contain the field "rows" array length equal to 1
    And the app data file "workspaces/{{Acme.local_id}}/runs/{{live}}/{{run}}.json" should contain the field "rows.0.outcome" equal to "cancelled"
    And the app data file "workspaces/{{Acme.local_id}}/runs/{{live}}/{{run}}.json" should contain the field "rows.0.steps" array length equal to 4
    And the app data file "workspaces/{{Acme.local_id}}/runs/{{live}}/{{run}}.json" should contain the field "rows.0.steps.0.phase" equal to "pre_request"
    And the app data file "workspaces/{{Acme.local_id}}/runs/{{live}}/{{run}}.json" should contain the field "rows.0.steps.0.state" equal to "passed"
    And the app data file "workspaces/{{Acme.local_id}}/runs/{{live}}/{{run}}.json" should contain the field "rows.0.steps.1.phase" equal to "request"
    And the app data file "workspaces/{{Acme.local_id}}/runs/{{live}}/{{run}}.json" should contain the field "rows.0.steps.1.state" equal to "passed"
    And the app data file "workspaces/{{Acme.local_id}}/runs/{{live}}/{{run}}.json" should contain the field "rows.0.steps.2.phase" equal to "post_response"
    And the app data file "workspaces/{{Acme.local_id}}/runs/{{live}}/{{run}}.json" should contain the field "rows.0.steps.2.owner_kind" equal to "collection"
    And the app data file "workspaces/{{Acme.local_id}}/runs/{{live}}/{{run}}.json" should contain the field "rows.0.steps.2.state" equal to "stopped"
    And the app data file "workspaces/{{Acme.local_id}}/runs/{{live}}/{{run}}.json" should contain the field "rows.0.steps.3.owner_name" equal to "S"
    And the app data file "workspaces/{{Acme.local_id}}/runs/{{live}}/{{run}}.json" should contain the field "rows.0.steps.3.state" equal to "not_run"
    And the app data file "workspaces/{{Acme.local_id}}/runs/{{live}}/{{run}}.json" should contain the field "rows.0.steps.3.checks" array length equal to 0
    And the app data file "workspaces/{{Acme.local_id}}/runs/{{live}}/{{run}}.json" should not contain "row_started_at"
    When I call "RunnerService.Get" with
      """
      { "local_id": "{{Acme.local_id}}", "run_id": "{{run}}" }
      """
    Then the call should succeed
    And the response should contain the field "status" equal to "stopped"
    And the response should contain the field "listing" array length equal to 2
    And the response should contain the field "listing.0.state" equal to "executed"
    And the response should contain the field "listing.1.name" equal to "T"
    And the response should contain the field "listing.1.state" equal to "not_run"
    And the response should contain the field "rows.0.steps.2.state" equal to "stopped"
    And the response field "progress.live" should not exist

  @exports_unchanged
  Scenario: The JSON and JUnit exports of a stopped run carry no planned rows, positions or steps
    When I call "RunnerService.Start" with
      """
      { "local_id": "{{Acme.local_id}}", "item_id": "{{live}}", "config": { "type": "functional", "rows": [{ "request_id": "{{s}}", "alias_id": "", "selected": true }, { "request_id": "{{t}}", "alias_id": "", "selected": true }], "functional": { "iterations": 1, "data_file": "", "delay_ms": 0, "persist_responses": false, "disable_logs": false, "stop_on_error": false, "keep_variable_values": true, "skip_stored_cookies": false, "save_cookies": false }, "environment_id": "" } }
      """
    Then the call should succeed
    And I save the response field "id" as "run"
    When I wait 500 ms
    And I call "RunnerService.Stop" with
      """
      { "local_id": "{{Acme.local_id}}", "run_id": "{{run}}" }
      """
    Then the call should succeed
    And a "runner:finished" event with the field "run_id" equal to "{{run}}" should have been emitted within 2000 ms
    And the app data file "workspaces/{{Acme.local_id}}/runs/{{live}}/{{run}}.json" should contain the field "planned" array length equal to 2
    When I call "RunnerService.Export" with
      """
      { "local_id": "{{Acme.local_id}}", "run_id": "{{run}}", "format": "json", "path": "{{temp_root}}/out/run.json" }
      """
    Then the call should succeed
    And the file "out/run.json" should contain the field "id" equal to "{{run}}"
    And the file "out/run.json" should contain the field "rows" array length equal to 1
    And the file "out/run.json" should contain the field "summary.total_requests" equal to "1"
    And the file "out/run.json" should not contain the field "planned"
    And the file "out/run.json" should not contain the field "listing"
    And the file "out/run.json" should not contain the field "rows.0.steps"
    And the file "out/run.json" should not contain the field "rows.0.position"
    And the file "out/run.json" should not contain "not_run"
    When I call "RunnerService.Export" with
      """
      { "local_id": "{{Acme.local_id}}", "run_id": "{{run}}", "format": "junit", "path": "{{temp_root}}/out/run.xml" }
      """
    Then the call should succeed
    And the file "out/run.xml" should contain "S [iteration 1]"
    And the file "out/run.xml" should not contain "T [iteration 1]"

  @stored_before
  Scenario: A run stored before planned rows were kept opens as before, with an empty listing
    Given the app data file "workspaces/{{Acme.local_id}}/runs/{{live}}/01JR0000000000000000000099.json" contains
      """
      { "version": 1, "id": "01JR0000000000000000000099", "status": "completed", "started_at": "2026-12-01T10:00:00Z", "finished_at": "2026-12-01T10:00:01Z", "environment_name": "", "data_file_name": "", "target": { "item_id": "{{live}}", "kind": "collection", "name": "Live" }, "config": { "type": "functional", "environment_id": "", "rows": [{ "request_id": "{{s}}", "alias_id": "", "selected": true }, { "request_id": "{{t}}", "alias_id": "", "selected": true }], "functional": { "data_file": "", "iterations": 1, "delay_ms": 0, "persist_responses": false, "disable_logs": false, "stop_on_error": false, "keep_variable_values": true, "skip_stored_cookies": false, "save_cookies": false } }, "rows": [{ "outcome": "passed", "request_id": "{{s}}", "alias_id": "", "alias_name": "", "name": "S", "method": "GET", "url": "http://localhost/s", "error": "", "response_key": "", "sent_request": { "method": "GET", "url": "http://localhost/s", "body": "", "headers": [] }, "folder_path": [], "tests": [], "script_errors": [], "console": [], "duration_ms": 5, "size_bytes": 2, "index": 0, "iteration": 0, "status": 200 }], "notices": [], "progress": { "current_name": "S", "current_row": 1, "iteration": 0, "completed": 1, "planned": 2, "tests_passed": 0, "tests_failed": 0, "elapsed_ms": 1000 }, "summary": { "iterations": 1, "total_requests": 1, "tests_passed": 0, "tests_failed": 0, "tests_skipped": 0, "avg_response_ms": 5, "duration_ms": 1000, "passed": 1, "failed": 0, "skipped": 0, "errors": 0, "cancelled": 0 } }
      """
    When I call "RunnerService.Get" with
      """
      { "local_id": "{{Acme.local_id}}", "run_id": "01JR0000000000000000000099" }
      """
    Then the call should succeed
    And the response should contain the field "status" equal to "completed"
    And the response should contain the field "rows" array length equal to 1
    And the response should contain the field "rows.0.name" equal to "S"
    And the response should contain the field "planned" array length equal to 0
    And the response should contain the field "listing" array length equal to 0
    And the response field "rows.0.steps" should not exist

  @xen_028 @stored_answers
  Scenario: A finished row tells an answered request from one with no response, and exports do not change
    Given the 1 "GET" request to "/taken" returns status 409 with the following response
      """
      {}
      """
    And the workspace file "acme/collections/live/t.yaml" contains
      """
      xenon: 1
      kind: request
      id: {{t}}
      name: T
      method: GET
      url: "{{api}}/taken"
      inheritScripts: false
      scripts:
        preRequest: |
          pm.sendRequest("http://127.0.0.1:1/down", function () {});
      """
    When I call "RunnerService.Start" with
      """
      { "local_id": "{{Acme.local_id}}", "item_id": "{{live}}", "config": { "type": "functional", "rows": [{ "request_id": "{{t}}", "alias_id": "", "selected": true }], "functional": { "iterations": 1, "data_file": "", "delay_ms": 0, "persist_responses": false, "disable_logs": false, "stop_on_error": false, "keep_variable_values": true, "skip_stored_cookies": false, "save_cookies": false }, "environment_id": "" } }
      """
    Then the call should succeed
    And I save the response field "id" as "run"
    And a "runner:finished" event with the field "run_id" equal to "{{run}}" should have been emitted within 5000 ms
    When I call "RunnerService.Get" with
      """
      { "local_id": "{{Acme.local_id}}", "run_id": "{{run}}" }
      """
    Then the call should succeed
    And the response should contain the field "rows.0.console.0.response.status_code" equal to "0"
    And the response should contain the field "rows.0.console.1.response.status_code" equal to "409"
    When I call "RunnerService.Export" with
      """
      { "local_id": "{{Acme.local_id}}", "run_id": "{{run}}", "format": "json", "path": "{{temp_root}}/out/run.json" }
      """
    Then the call should succeed
    And the file "out/run.json" should contain the field "rows.0.console" array length equal to 2
    And the file "out/run.json" should not contain the field "rows.0.console.1.status"
