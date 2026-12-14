#language: en
#utf-8

@all @xen_026 @runner @run_live_rows
Feature: A functional run lists every planned row live, with the running one and the ones still waiting
  A functional run keeps a snapshot of its planned rows ("planned") and the Runner reads the run as a
  "listing": every planned row of every iteration, in the order the rows ran, each "executed",
  "running", "pending" or "not_run". The running row is published on "runner:progress" as soon as it
  starts (its position and start time), not only when it ends. Rows a setNextRequest jump passes over,
  and rows that never started because the run stopped, are "not_run". Performance runs keep their
  aggregate view: no planned rows, no listing, no live row.

  Background:
    Given the workspace "Acme" exists
    And the "api" variable is set to the mocked api url
    And the "live" variable is set to "01JR0000000000000000000050"
    And the "a" variable is set to "01JR0000000000000000000051"
    And the "b" variable is set to "01JR0000000000000000000052"
    And the "c" variable is set to "01JR0000000000000000000053"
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
        - a.yaml
        - b.yaml
        - c.yaml
      """
    And the workspace file "acme/collections/live/a.yaml" contains
      """
      xenon: 1
      kind: request
      id: {{a}}
      name: A
      method: GET
      url: "{{api}}/a"
      """
    And the workspace file "acme/collections/live/b.yaml" contains
      """
      xenon: 1
      kind: request
      id: {{b}}
      name: B
      method: GET
      url: "{{api}}/b"
      """
    And the workspace file "acme/collections/live/c.yaml" contains
      """
      xenon: 1
      kind: request
      id: {{c}}
      name: C
      method: GET
      url: "{{api}}/c"
      """

  @listed_up_front
  Scenario: Every planned row of every iteration is listed from the start, one running and the rest pending
    Given the "GET" requests to "/b" respond after 1500ms
    When I call "RunnerService.Start" with
      """
      { "local_id": "{{Acme.local_id}}", "item_id": "{{live}}", "config": { "type": "functional", "rows": [{ "request_id": "{{a}}", "alias_id": "", "selected": true }, { "request_id": "{{b}}", "alias_id": "", "selected": true }, { "request_id": "{{c}}", "alias_id": "", "selected": true }], "functional": { "iterations": 2, "data_file": "", "delay_ms": 0, "persist_responses": false, "disable_logs": false, "stop_on_error": false, "keep_variable_values": true, "skip_stored_cookies": false, "save_cookies": false }, "environment_id": "" } }
      """
    Then the call should succeed
    And I save the response field "id" as "run"
    When I wait 500 ms
    And I call "RunnerService.Get" with
      """
      { "local_id": "{{Acme.local_id}}", "run_id": "{{run}}" }
      """
    Then the call should succeed
    And the response should contain the field "status" equal to "running"
    And the response should contain the field "planned" array length equal to 3
    And the response should contain the field "planned.0.name" equal to "A"
    And the response should contain the field "planned.0.method" equal to "GET"
    And the response should contain the field "planned.1.position" equal to "1"
    And the response should contain the field "planned.2.name" equal to "C"
    And the response should contain the field "listing" array length equal to 6
    And the response should contain the field "listing.0.iteration" equal to "0"
    And the response should contain the field "listing.0.position" equal to "0"
    And the response should contain the field "listing.0.state" equal to "executed"
    And the response should contain the field "listing.0.result_index" equal to "0"
    And the response should contain the field "listing.1.position" equal to "1"
    And the response should contain the field "listing.1.state" equal to "running"
    And the response should contain the field "listing.1.result_index" equal to "-1"
    And the response should contain the field "listing.1.name" equal to "B"
    And the response should contain the field "listing.2.state" equal to "pending"
    And the response should contain the field "listing.3.iteration" equal to "1"
    And the response should contain the field "listing.3.position" equal to "0"
    And the response should contain the field "listing.3.state" equal to "pending"
    And the response should contain the field "listing.5.iteration" equal to "1"
    And the response should contain the field "listing.5.state" equal to "pending"
    And the response should contain the field "progress.position" equal to "1"
    And the response should contain the field "progress.row_started_at" matching "^\d{4}-\d{2}-\d{2}T"
    And a "runner:finished" event with the field "run_id" equal to "{{run}}" should have been emitted within 5000 ms
    When I call "RunnerService.Get" with
      """
      { "local_id": "{{Acme.local_id}}", "run_id": "{{run}}" }
      """
    Then the call should succeed
    And the response should contain the field "listing" array length equal to 6
    And the response should contain the field "listing.1.state" equal to "executed"
    And the response should contain the field "listing.5.state" equal to "executed"
    And the response should contain the field "listing.5.result_index" equal to "5"
    And the response should contain the field "rows.4.position" equal to "1"

  @row_start_published
  Scenario: The running row is published when it starts, before it finishes
    Given the "GET" requests to "/a" respond after 1500ms
    And the "GET" requests to "/b" respond after 500ms
    When I call "RunnerService.Start" with
      """
      { "local_id": "{{Acme.local_id}}", "item_id": "{{live}}", "config": { "type": "functional", "rows": [{ "request_id": "{{a}}", "alias_id": "", "selected": true }, { "request_id": "{{b}}", "alias_id": "", "selected": true }], "functional": { "iterations": 1, "data_file": "", "delay_ms": 0, "persist_responses": false, "disable_logs": false, "stop_on_error": false, "keep_variable_values": true, "skip_stored_cookies": false, "save_cookies": false }, "environment_id": "" } }
      """
    Then the call should succeed
    And I save the response field "id" as "run"
    And a "runner:progress" event with the field "progress.current_name" equal to "A" should have been emitted within 500 ms
    And a "runner:progress" event with the field "progress.row_started_at" matching "^\d{4}-\d{2}-\d{2}T" should have been emitted within 500 ms
    And the event "runner:finished" should have been emitted 0 times
    And a "runner:progress" event with the field "progress.current_name" equal to "B" should have been emitted within 3000 ms
    And a "runner:progress" event with the field "progress.position" equal to "1" should have been emitted within 3000 ms
    And a "runner:finished" event with the field "run_id" equal to "{{run}}" should have been emitted within 3000 ms
    And the last "runner:progress" event should contain the field "progress.row_started_at" equal to ""

  @forward_jump
  Scenario: Rows a forward setNextRequest jump passes over are not run, listed where the jump passed them
    Given the workspace file "acme/collections/live/a.yaml" contains
      """
      xenon: 1
      kind: request
      id: {{a}}
      name: A
      method: GET
      url: "{{api}}/a"
      scripts:
        postResponse: pm.execution.setNextRequest('C')
      """
    When I call "RunnerService.Start" with
      """
      { "local_id": "{{Acme.local_id}}", "item_id": "{{live}}", "config": { "type": "functional", "rows": [{ "request_id": "{{a}}", "alias_id": "", "selected": true }, { "request_id": "{{b}}", "alias_id": "", "selected": true }, { "request_id": "{{c}}", "alias_id": "", "selected": true }], "functional": { "iterations": 1, "data_file": "", "delay_ms": 0, "persist_responses": false, "disable_logs": false, "stop_on_error": false, "keep_variable_values": true, "skip_stored_cookies": false, "save_cookies": false }, "environment_id": "" } }
      """
    Then the call should succeed
    And I save the response field "id" as "run"
    And a "runner:finished" event with the field "run_id" equal to "{{run}}" should have been emitted within 5000 ms
    When I call "RunnerService.Get" with
      """
      { "local_id": "{{Acme.local_id}}", "run_id": "{{run}}" }
      """
    Then the call should succeed
    And the response should contain the field "rows" array length equal to 2
    And the response should contain the field "summary.total_requests" equal to "2"
    And the response should contain the field "listing" array length equal to 3
    And the response should contain the field "listing.0.state" equal to "executed"
    And the response should contain the field "listing.1.position" equal to "1"
    And the response should contain the field "listing.1.name" equal to "B"
    And the response should contain the field "listing.1.state" equal to "not_run"
    And the response should contain the field "listing.1.result_index" equal to "-1"
    And the response should contain the field "listing.2.position" equal to "2"
    And the response should contain the field "listing.2.state" equal to "executed"
    And the response should contain the field "listing.2.result_index" equal to "1"

  @backward_jump
  Scenario: Rows repeated by a backward jump are listed in the order they ran
    Given the workspace file "acme/collections/live/c.yaml" contains
      """
      xenon: 1
      kind: request
      id: {{c}}
      name: C
      method: GET
      url: "{{api}}/c"
      scripts:
        postResponse: |
          if (!pm.collectionVariables.get("looped")) {
            pm.collectionVariables.set("looped", "yes");
            pm.execution.setNextRequest("B");
          }
      """
    When I call "RunnerService.Start" with
      """
      { "local_id": "{{Acme.local_id}}", "item_id": "{{live}}", "config": { "type": "functional", "rows": [{ "request_id": "{{a}}", "alias_id": "", "selected": true }, { "request_id": "{{b}}", "alias_id": "", "selected": true }, { "request_id": "{{c}}", "alias_id": "", "selected": true }], "functional": { "iterations": 1, "data_file": "", "delay_ms": 0, "persist_responses": false, "disable_logs": false, "stop_on_error": false, "keep_variable_values": false, "skip_stored_cookies": false, "save_cookies": false }, "environment_id": "" } }
      """
    Then the call should succeed
    And I save the response field "id" as "run"
    And a "runner:finished" event with the field "run_id" equal to "{{run}}" should have been emitted within 5000 ms
    When I call "RunnerService.Get" with
      """
      { "local_id": "{{Acme.local_id}}", "run_id": "{{run}}" }
      """
    Then the call should succeed
    And the response should contain the field "rows" array length equal to 5
    And the response should contain the field "listing" array length equal to 5
    And the response should contain the field "listing.0.name" equal to "A"
    And the response should contain the field "listing.1.name" equal to "B"
    And the response should contain the field "listing.2.name" equal to "C"
    And the response should contain the field "listing.3.name" equal to "B"
    And the response should contain the field "listing.3.state" equal to "executed"
    And the response should contain the field "listing.3.result_index" equal to "3"
    And the response should contain the field "listing.4.name" equal to "C"
    And the response should contain the field "listing.4.result_index" equal to "4"

  @stop
  Scenario: Stopping a run cancels the running row and leaves every unstarted row not run
    Given the "GET" requests to "/b" respond after 3000ms
    When I call "RunnerService.Start" with
      """
      { "local_id": "{{Acme.local_id}}", "item_id": "{{live}}", "config": { "type": "functional", "rows": [{ "request_id": "{{a}}", "alias_id": "", "selected": true }, { "request_id": "{{b}}", "alias_id": "", "selected": true }, { "request_id": "{{c}}", "alias_id": "", "selected": true }], "functional": { "iterations": 2, "data_file": "", "delay_ms": 0, "persist_responses": false, "disable_logs": false, "stop_on_error": false, "keep_variable_values": true, "skip_stored_cookies": false, "save_cookies": false }, "environment_id": "" } }
      """
    Then the call should succeed
    And I save the response field "id" as "run"
    When I wait 300 ms
    And I call "RunnerService.Stop" with
      """
      { "local_id": "{{Acme.local_id}}", "run_id": "{{run}}" }
      """
    Then the call should succeed
    And a "runner:finished" event with the field "run_id" equal to "{{run}}" should have been emitted within 2000 ms
    When I call "RunnerService.Get" with
      """
      { "local_id": "{{Acme.local_id}}", "run_id": "{{run}}" }
      """
    Then the call should succeed
    And the response should contain the field "status" equal to "stopped"
    And the response should contain the field "summary.total_requests" equal to "2"
    And the response should contain the field "listing" array length equal to 6
    And the response should contain the field "listing.0.state" equal to "executed"
    And the response should contain the field "listing.1.state" equal to "executed"
    And the response should contain the field "listing.1.result_index" equal to "1"
    And the response should contain the field "rows.1.outcome" equal to "cancelled"
    And the response should contain the field "listing.2.state" equal to "not_run"
    And the response should contain the field "listing.3.iteration" equal to "1"
    And the response should contain the field "listing.3.state" equal to "not_run"
    And the response should contain the field "listing.5.state" equal to "not_run"

  @stop_on_error
  Scenario: A run stopped on error lists the rows after the failing one as not run
    Given the "closed" variable is set to a closed port url
    And the workspace file "acme/collections/live/a.yaml" contains
      """
      xenon: 1
      kind: request
      id: {{a}}
      name: A
      method: GET
      url: "{{closed}}/a"
      """
    When I call "RunnerService.Start" with
      """
      { "local_id": "{{Acme.local_id}}", "item_id": "{{live}}", "config": { "type": "functional", "rows": [{ "request_id": "{{a}}", "alias_id": "", "selected": true }, { "request_id": "{{b}}", "alias_id": "", "selected": true }, { "request_id": "{{c}}", "alias_id": "", "selected": true }], "functional": { "iterations": 1, "data_file": "", "delay_ms": 0, "persist_responses": false, "disable_logs": false, "stop_on_error": true, "keep_variable_values": true, "skip_stored_cookies": false, "save_cookies": false }, "environment_id": "" } }
      """
    Then the call should succeed
    And I save the response field "id" as "run"
    And a "runner:finished" event with the field "run_id" equal to "{{run}}" should have been emitted within 5000 ms
    And the last "runner:finished" event should contain the field "status" equal to "stopped_on_error"
    When I call "RunnerService.Get" with
      """
      { "local_id": "{{Acme.local_id}}", "run_id": "{{run}}" }
      """
    Then the call should succeed
    And the response should contain the field "listing" array length equal to 3
    And the response should contain the field "listing.0.state" equal to "executed"
    And the response should contain the field "listing.1.state" equal to "not_run"
    And the response should contain the field "listing.2.state" equal to "not_run"

  @throttled
  Scenario: Live progress stays throttled for a script that records hundreds of checks
    Given the "GET" requests to "/a" respond after 1000ms
    And the workspace file "acme/collections/live/a.yaml" contains
      """
      xenon: 1
      kind: request
      id: {{a}}
      name: A
      method: GET
      url: "{{api}}/a"
      scripts:
        preRequest: |
          for (let i = 0; i < 500; i++) {
            pm.test("check " + i, function () { pm.expect(i).to.be.at.least(0); });
          }
      """
    When I call "RunnerService.Start" with
      """
      { "local_id": "{{Acme.local_id}}", "item_id": "{{live}}", "config": { "type": "functional", "rows": [{ "request_id": "{{a}}", "alias_id": "", "selected": true }, { "request_id": "{{b}}", "alias_id": "", "selected": true }], "functional": { "iterations": 1, "data_file": "", "delay_ms": 0, "persist_responses": false, "disable_logs": false, "stop_on_error": false, "keep_variable_values": true, "skip_stored_cookies": false, "save_cookies": false }, "environment_id": "" } }
      """
    Then the call should succeed
    And I save the response field "id" as "run"
    And a "runner:finished" event with the field "run_id" equal to "{{run}}" should have been emitted within 5000 ms
    And the event "runner:progress" should have been emitted at most 30 times
    And a "runner:progress" event with the field "progress.live.steps.0.checks.499.label" equal to "check 499" should have been emitted within 100 ms
    And a "runner:progress" event with the field "progress.live.steps.0.checks.499.state" equal to "passed" should have been emitted within 100 ms
    And the last "runner:finished" event should contain the field "summary.tests_passed" equal to "500"

  @performance_unchanged
  Scenario: A performance run has no planned rows, no listing and no live row
    When I call "RunnerService.Start" with
      """
      { "local_id": "{{Acme.local_id}}", "item_id": "{{live}}", "config": { "type": "performance", "rows": [{ "request_id": "{{a}}", "alias_id": "", "selected": true }], "functional": { "iterations": 1, "data_file": "", "delay_ms": 0, "persist_responses": false, "disable_logs": false, "stop_on_error": false, "keep_variable_values": true, "skip_stored_cookies": false, "save_cookies": false }, "performance": { "virtual_users": 1, "duration_seconds": 1, "data_file": "", "profile": { "kind": "fixed", "initial_users": 0, "ramp_seconds": 0, "base_users": 0, "spike_seconds": 0, "peak_seconds": 0 } }, "environment_id": "" } }
      """
    Then the call should succeed
    And I save the response field "id" as "run"
    And a "runner:finished" event with the field "run_id" equal to "{{run}}" should have been emitted within 10000 ms
    And the last "runner:progress" event should contain the field "progress.row_started_at" equal to ""
    And the last "runner:progress" event should contain the field "progress.live" equal to "null"
    When I call "RunnerService.Get" with
      """
      { "local_id": "{{Acme.local_id}}", "run_id": "{{run}}" }
      """
    Then the call should succeed
    And the response should contain the field "planned" array length equal to 0
    And the response should contain the field "listing" array length equal to 0
