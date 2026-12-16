#language: en
#utf-8

@all @xen_026 @runner @run_live_steps
Feature: The running row shows its scripts, request, checks and console live
  While a functional row runs, "runner:progress" carries "progress.live": the row's steps in
  execution order (pre-request scripts collection → folder → request, the request, then the
  post-response scripts), each with a state, and under each script the pm.test and pm.sendRequest
  calls it can reach, in the order it makes them, found before it runs and listed as waiting. Text it
  evaluates from a variable is followed too, and the list is made again when the script starts. Calls
  in functions it only defines are not listed. Checks resolve as they happen: a literal name keeps its
  name, a partly known one shows "…" and an unknown one "Test #n" until it runs, calls the scan missed
  are appended, and listed calls that never run end as "not_run". Console lines of the row stream
  in "progress.live.console". Live text is masked like the finished row. Single sends never
  publish runner progress.

  Background:
    Given the workspace "Acme" exists
    And the "api" variable is set to the mocked api url
    And the "live" variable is set to "01JR0000000000000000000050"
    And the "inner" variable is set to "01JR0000000000000000000054"
    And the "s" variable is set to "01JR0000000000000000000055"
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
        - inner
      scripts:
        preRequest: console.log("live pre")
      """
    And the workspace file "acme/collections/live/inner/folder.yaml" contains
      """
      xenon: 1
      kind: folder
      id: {{inner}}
      name: Inner
      order:
        - s.yaml
      scripts:
        preRequest: pm.test("folder ready", function () {});
      """
    And the "GET" requests to "/s" respond after 1500ms

  @steps_and_scan
  Scenario: The steps are listed in execution order with the scanned checks waiting before they run
    Given the workspace file "acme/collections/live/inner/s.yaml" contains
      """
      xenon: 1
      kind: request
      id: {{s}}
      name: S
      method: GET
      url: "{{api}}/s"
      scripts:
        postResponse: |
          pm.test("status is 200", function () { pm.response.to.have.status(200); });
          const name = ["dynamic"].pop();
          pm.test(name, function () {});
          pm.sendRequest("{{api}}/slow", function () {});
          const target = ["{{api}}/other"].pop();
          pm.sendRequest(target, function () {});
          // pm.test("commented", function () {});
          if (pm.response.code === 999) {
            pm.test("never", function () {});
          }
      """
    When I call "RunnerService.Start" with
      """
      { "local_id": "{{Acme.local_id}}", "item_id": "{{live}}", "config": { "type": "functional", "rows": [{ "request_id": "{{s}}", "alias_id": "", "selected": true }], "functional": { "iterations": 1, "data_file": "", "delay_ms": 0, "persist_responses": false, "disable_logs": false, "stop_on_error": false, "keep_variable_values": true, "skip_stored_cookies": false, "save_cookies": false }, "environment_id": "" } }
      """
    Then the call should succeed
    And I save the response field "id" as "run"
    And a "runner:progress" event with the field "progress.live.steps.2.state" equal to "running" should have been emitted within 1000 ms
    And the event "runner:finished" should have been emitted 0 times
    And the last "runner:progress" event should contain the field "progress.live.steps.0.phase" equal to "pre_request"
    And the last "runner:progress" event should contain the field "progress.live.steps.0.owner_kind" equal to "collection"
    And the last "runner:progress" event should contain the field "progress.live.steps.0.owner_name" equal to "Live"
    And the last "runner:progress" event should contain the field "progress.live.steps.0.state" equal to "passed"
    And the last "runner:progress" event should contain the field "progress.live.steps.1.phase" equal to "pre_request"
    And the last "runner:progress" event should contain the field "progress.live.steps.1.owner_kind" equal to "folder"
    And the last "runner:progress" event should contain the field "progress.live.steps.1.owner_name" equal to "Inner"
    And the last "runner:progress" event should contain the field "progress.live.steps.1.state" equal to "passed"
    And the last "runner:progress" event should contain the field "progress.live.steps.1.checks.0.label" equal to "folder ready"
    And the last "runner:progress" event should contain the field "progress.live.steps.1.checks.0.state" equal to "passed"
    And the last "runner:progress" event should contain the field "progress.live.steps.2.phase" equal to "request"
    And the last "runner:progress" event should contain the field "progress.live.steps.2.owner_kind" equal to ""
    And the last "runner:progress" event should contain the field "progress.live.steps.3.phase" equal to "post_response"
    And the last "runner:progress" event should contain the field "progress.live.steps.3.owner_kind" equal to "request"
    And the last "runner:progress" event should contain the field "progress.live.steps.3.owner_name" equal to "S"
    And the last "runner:progress" event should contain the field "progress.live.steps.3.state" equal to "waiting"
    And the last "runner:progress" event should contain the field "progress.live.steps.3.checks.0.kind" equal to "test"
    And the last "runner:progress" event should contain the field "progress.live.steps.3.checks.0.label" equal to "status is 200"
    And the last "runner:progress" event should contain the field "progress.live.steps.3.checks.0.state" equal to "waiting"
    And the last "runner:progress" event should contain the field "progress.live.steps.3.checks.0.expected" equal to "true"
    And the last "runner:progress" event should contain the field "progress.live.steps.3.checks.1.label" equal to "Test #2"
    And the last "runner:progress" event should contain the field "progress.live.steps.3.checks.2.kind" equal to "send_request"
    And the last "runner:progress" event should contain the field "progress.live.steps.3.checks.2.label" equal to "GET {{api}}/slow"
    And the last "runner:progress" event should contain the field "progress.live.steps.3.checks.3.label" equal to "pm.sendRequest #2"
    And the last "runner:progress" event should contain the field "progress.live.steps.3.checks.4.label" equal to "never"
    And the last "runner:progress" event should contain the field "progress.live.console.0.summary" equal to "live pre"
    And a "runner:finished" event with the field "run_id" equal to "{{run}}" should have been emitted within 5000 ms
    And the last "runner:finished" event should contain the field "summary.tests_passed" equal to "3"

  @live_before_finish
  Scenario: A check and a pm.sendRequest resolve while the script still runs, before the row finishes
    Given the "GET" requests to "/s" respond after 0ms
    And the "GET" requests to "/slow" respond after 1500ms
    And the workspace file "acme/collections/live/inner/s.yaml" contains
      """
      xenon: 1
      kind: request
      id: {{s}}
      name: S
      method: GET
      url: "{{api}}/s"
      scripts:
        preRequest: |
          pm.test("first", function () {});
          pm.sendRequest("{{api}}/slow", function () {
            pm.test("after slow", function () {});
          });
      """
    When I call "RunnerService.Start" with
      """
      { "local_id": "{{Acme.local_id}}", "item_id": "{{live}}", "config": { "type": "functional", "rows": [{ "request_id": "{{s}}", "alias_id": "", "selected": true }], "functional": { "iterations": 1, "data_file": "", "delay_ms": 0, "persist_responses": false, "disable_logs": false, "stop_on_error": false, "keep_variable_values": true, "skip_stored_cookies": false, "save_cookies": false }, "environment_id": "" } }
      """
    Then the call should succeed
    And I save the response field "id" as "run"
    And a "runner:progress" event with the field "progress.live.steps.2.checks.1.state" equal to "running" should have been emitted within 1000 ms
    And the event "runner:finished" should have been emitted 0 times
    And the last "runner:progress" event should contain the field "progress.live.steps.2.state" equal to "running"
    And the last "runner:progress" event should contain the field "progress.live.steps.2.checks.0.label" equal to "first"
    And the last "runner:progress" event should contain the field "progress.live.steps.2.checks.0.state" equal to "passed"
    And the last "runner:progress" event should contain the field "progress.live.steps.2.checks.1.kind" equal to "send_request"
    And the last "runner:progress" event should contain the field "progress.live.steps.2.checks.2.label" equal to "after slow"
    And the last "runner:progress" event should contain the field "progress.live.steps.2.checks.2.state" equal to "waiting"
    And the last "runner:progress" event should contain the field "progress.live.steps.3.phase" equal to "request"
    And the last "runner:progress" event should contain the field "progress.live.steps.3.state" equal to "waiting"
    When I call "RunnerService.Get" with
      """
      { "local_id": "{{Acme.local_id}}", "run_id": "{{run}}" }
      """
    Then the call should succeed
    And the response should contain the field "progress.live.steps.2.checks.0.state" equal to "passed"
    And the response should contain the field "progress.live.steps.2.checks.1.state" equal to "running"
    And the response should contain the field "progress.row_started_at" matching "^\d{4}-\d{2}-\d{2}T"
    And a "runner:progress" event with the field "progress.live.steps.2.checks.1.state" equal to "done" should have been emitted within 3000 ms
    And a "runner:finished" event with the field "run_id" equal to "{{run}}" should have been emitted within 3000 ms

  @appended_and_not_run
  Scenario: Calls the scan missed are appended and listed calls that never run end as not run
    Given the workspace file "acme/collections/live/inner/s.yaml" contains
      """
      xenon: 1
      kind: request
      id: {{s}}
      name: S
      method: GET
      url: "{{api}}/s"
      scripts:
        preRequest: |
          for (let i = 0; i < 3; i++) {
            pm.test("loop", function () {});
          }
          if (pm.info.requestName === "nobody") {
            pm.test("never", function () {});
          }
          pm.test.skip("later", function () {});
      """
    When I call "RunnerService.Start" with
      """
      { "local_id": "{{Acme.local_id}}", "item_id": "{{live}}", "config": { "type": "functional", "rows": [{ "request_id": "{{s}}", "alias_id": "", "selected": true }], "functional": { "iterations": 1, "data_file": "", "delay_ms": 0, "persist_responses": false, "disable_logs": false, "stop_on_error": false, "keep_variable_values": true, "skip_stored_cookies": false, "save_cookies": false }, "environment_id": "" } }
      """
    Then the call should succeed
    And I save the response field "id" as "run"
    And a "runner:progress" event with the field "progress.live.steps.3.state" equal to "running" should have been emitted within 1000 ms
    And the last "runner:progress" event should contain the field "progress.live.steps.2.owner_name" equal to "S"
    And the last "runner:progress" event should contain the field "progress.live.steps.2.state" equal to "passed"
    And the last "runner:progress" event should contain the field "progress.live.steps.2.checks.0.label" equal to "loop"
    And the last "runner:progress" event should contain the field "progress.live.steps.2.checks.0.state" equal to "passed"
    And the last "runner:progress" event should contain the field "progress.live.steps.2.checks.0.expected" equal to "true"
    And the last "runner:progress" event should contain the field "progress.live.steps.2.checks.1.label" equal to "never"
    And the last "runner:progress" event should contain the field "progress.live.steps.2.checks.1.state" equal to "not_run"
    And the last "runner:progress" event should contain the field "progress.live.steps.2.checks.2.label" equal to "later"
    And the last "runner:progress" event should contain the field "progress.live.steps.2.checks.2.state" equal to "skipped"
    And the last "runner:progress" event should contain the field "progress.live.steps.2.checks.3.label" equal to "loop"
    And the last "runner:progress" event should contain the field "progress.live.steps.2.checks.3.state" equal to "passed"
    And the last "runner:progress" event should contain the field "progress.live.steps.2.checks.3.expected" equal to "false"
    And the last "runner:progress" event should contain the field "progress.live.steps.2.checks.4.expected" equal to "false"
    And a "runner:finished" event with the field "run_id" equal to "{{run}}" should have been emitted within 5000 ms

  @xen_027 @defined_not_listed
  Scenario: Checks inside a function a script only stores as text are listed by the script that runs it
    Given the workspace file "acme/collections/live/inner/s.yaml" contains
      """
      xenon: 1
      kind: request
      id: {{s}}
      name: S
      method: GET
      url: "{{api}}/s"
      scripts:
        preRequest: |
          const library = function () {
            pm.test("library ready", function () {});
            pm.sendRequest("{{api}}/unused", function () {});
          };
          pm.collectionVariables.set("library", "(" + library.toString() + ")");
        postResponse: |
          const library = eval(pm.collectionVariables.get("library"));
          library();
          pm.sendRequest("{{api}}/slow", function () {});
      """
    And the "GET" requests to "/unused" respond after 0ms
    And the "GET" requests to "/slow" respond after 1500ms
    When I call "RunnerService.Start" with
      """
      { "local_id": "{{Acme.local_id}}", "item_id": "{{live}}", "config": { "type": "functional", "rows": [{ "request_id": "{{s}}", "alias_id": "", "selected": true }], "functional": { "iterations": 1, "data_file": "", "delay_ms": 0, "persist_responses": false, "disable_logs": false, "stop_on_error": false, "keep_variable_values": true, "skip_stored_cookies": false, "save_cookies": false }, "environment_id": "" } }
      """
    Then the call should succeed
    And I save the response field "id" as "run"
    And a "runner:progress" event with the field "progress.live.steps.3.state" equal to "running" should have been emitted within 1000 ms
    And the last "runner:progress" event should contain the field "progress.live.steps.2.owner_name" equal to "S"
    And the last "runner:progress" event should contain the field "progress.live.steps.2.state" equal to "passed"
    And the last "runner:progress" event should contain the field "progress.live.steps.2.checks" equal to "[]"
    And the last "runner:progress" event should contain the field "progress.live.steps.4.checks.0.label" equal to "GET {{api}}/slow"
    And a "runner:progress" event with the field "progress.live.steps.4.checks.0.label" equal to "library ready" should have been emitted within 3000 ms
    And a "runner:progress" event with the field "progress.live.steps.4.checks.1.state" equal to "done" should have been emitted within 1000 ms
    And the event "runner:finished" should have been emitted 0 times
    And the last "runner:progress" event should contain the field "progress.live.steps.2.checks" equal to "[]"
    And the last "runner:progress" event should contain the field "progress.live.steps.4.checks.0.state" equal to "passed"
    And the last "runner:progress" event should contain the field "progress.live.steps.4.checks.0.expected" equal to "true"
    And the last "runner:progress" event should contain the field "progress.live.steps.4.checks.1.label" equal to "GET {{api}}/unused"
    And the last "runner:progress" event should contain the field "progress.live.steps.4.checks.2.label" equal to "GET {{api}}/slow"
    And a "runner:finished" event with the field "run_id" equal to "{{run}}" should have been emitted within 5000 ms
    And the last "runner:finished" event should contain the field "summary.tests_passed" equal to "2"

  @xen_027 @reached_listed
  Scenario: Only the checks a script can reach are listed before it runs
    Given the workspace file "acme/collections/live/inner/s.yaml" contains
      """
      xenon: 1
      kind: request
      id: {{s}}
      name: S
      method: GET
      url: "{{api}}/s"
      scripts:
        postResponse: |
          function inner() { pm.test("inner", function () {}); }
          const outer = () => { pm.test("outer", function () {}); inner(); };
          function unused() { pm.test("unused", function () {}); alsoUnused(); }
          function alsoUnused() { pm.test("also unused", function () {}); }
          const helpers = {
            called() { pm.test("method", function () {}); },
            ignored() { pm.test("ignored method", function () {}); },
          };
          const each = function () { pm.test("callback", function () {}); };
          outer();
          helpers.called();
          [1].forEach(each);
          (() => { pm.test("immediate", function () {}); })();
          if (pm.info.requestName === "nobody") { pm.test("condition", function () {}); }
          var response = pm.sendRequest("{{api}}/var");
      """
    And the "GET" requests to "/var" respond after 0ms
    When I call "RunnerService.Start" with
      """
      { "local_id": "{{Acme.local_id}}", "item_id": "{{live}}", "config": { "type": "functional", "rows": [{ "request_id": "{{s}}", "alias_id": "", "selected": true }], "functional": { "iterations": 1, "data_file": "", "delay_ms": 0, "persist_responses": false, "disable_logs": false, "stop_on_error": false, "keep_variable_values": true, "skip_stored_cookies": false, "save_cookies": false }, "environment_id": "" } }
      """
    Then the call should succeed
    And I save the response field "id" as "run"
    And a "runner:progress" event with the field "progress.live.steps.2.state" equal to "running" should have been emitted within 1000 ms
    And the last "runner:progress" event should contain the field "progress.live.steps.3.checks.0.label" equal to "outer"
    And the last "runner:progress" event should contain the field "progress.live.steps.3.checks.1.label" equal to "inner"
    And the last "runner:progress" event should contain the field "progress.live.steps.3.checks.2.label" equal to "method"
    And the last "runner:progress" event should contain the field "progress.live.steps.3.checks.3.label" equal to "callback"
    And the last "runner:progress" event should contain the field "progress.live.steps.3.checks.4.label" equal to "immediate"
    And the last "runner:progress" event should contain the field "progress.live.steps.3.checks.5.label" equal to "condition"
    And the last "runner:progress" event should contain the field "progress.live.steps.3.checks.6.label" equal to "GET {{api}}/var"
    When I call "RunnerService.Get" with
      """
      { "local_id": "{{Acme.local_id}}", "run_id": "{{run}}" }
      """
    Then the call should succeed
    And the response should contain the field "progress.live.steps.3.checks" array length equal to 7
    And the response field "progress.live.steps.3.checks" should contain 7 items with "state" equal to "waiting"
    And a "runner:finished" event with the field "run_id" equal to "{{run}}" should have been emitted within 5000 ms

  @xen_028 @library_pending
  Scenario: The checks a script reaches through a stored library are waiting before they run
    Given I call "VariableService.SaveTable" with
      """
      { "local_id": "{{Acme.local_id}}", "scope": "globals", "rows": [ { "key": "library", "initial_value": "(function () { const T = (name, fn) => pm.test(name, fn); const get = (path) => pm.sendRequest({ url: '{{api}}' + path, method: 'GET' }); const steps = {}; steps.build = async (kind) => { T('build ' + kind, () => {}); await get('/slow'); T(`built ${pm.response.code} ${kind}`, () => {}); }; steps.other = () => { T('never called', () => {}); }; globalThis.lib = steps; })();", "enabled": true } ] }
      """
    And the "GET" requests to "/slow" respond after 0ms
    And the workspace file "acme/collections/live/inner/s.yaml" contains
      """
      xenon: 1
      kind: request
      id: {{s}}
      name: S
      method: GET
      url: "{{api}}/s"
      scripts:
        postResponse: |
          eval(pm.globals.get("library"));
          await lib.build("campaign");
          pm.test(pm.info.requestName + "!", () => {});
      """
    When I call "RunnerService.Start" with
      """
      { "local_id": "{{Acme.local_id}}", "item_id": "{{live}}", "config": { "type": "functional", "rows": [{ "request_id": "{{s}}", "alias_id": "", "selected": true }], "functional": { "iterations": 1, "data_file": "", "delay_ms": 0, "persist_responses": false, "disable_logs": false, "stop_on_error": false, "keep_variable_values": true, "skip_stored_cookies": false, "save_cookies": false }, "environment_id": "" } }
      """
    Then the call should succeed
    And I save the response field "id" as "run"
    And a "runner:progress" event with the field "progress.live.steps.2.state" equal to "running" should have been emitted within 1000 ms
    And the last "runner:progress" event should contain the field "progress.live.steps.3.checks.0.label" equal to "build campaign"
    And the last "runner:progress" event should contain the field "progress.live.steps.3.checks.0.state" equal to "waiting"
    And the last "runner:progress" event should contain the field "progress.live.steps.3.checks.1.label" equal to "GET {{api}}/slow"
    And the last "runner:progress" event should contain the field "progress.live.steps.3.checks.2.label" equal to "built … campaign"
    And the last "runner:progress" event should contain the field "progress.live.steps.3.checks.2.expected" equal to "true"
    And the last "runner:progress" event should contain the field "progress.live.steps.3.checks.3.label" equal to "Test #3"
    When I call "RunnerService.Get" with
      """
      { "local_id": "{{Acme.local_id}}", "run_id": "{{run}}" }
      """
    Then the call should succeed
    And the response should contain the field "progress.live.steps.3.checks" array length equal to 4
    And the response field "progress.live.steps.3.checks" should contain 4 items with "state" equal to "waiting"
    And a "runner:finished" event with the field "run_id" equal to "{{run}}" should have been emitted within 5000 ms
    And the last "runner:finished" event should contain the field "summary.tests_passed" equal to "4"

  @xen_028 @library_loop
  Scenario: A loop over a list written in the script lists its checks once per element
    Given the workspace file "acme/collections/live/inner/s.yaml" contains
      """
      xenon: 1
      kind: request
      id: {{s}}
      name: S
      method: GET
      url: "{{api}}/s"
      scripts:
        postResponse: |
          const T = (name, fn) => pm.test(name, fn);
          for (const [kind, ready] of [["p", true], ["e", false]]) {
            T("campaign " + kind.toUpperCase(), () => {});
            if (kind === "e") { T("excluded " + kind, () => {}); }
          }
      """
    When I call "RunnerService.Start" with
      """
      { "local_id": "{{Acme.local_id}}", "item_id": "{{live}}", "config": { "type": "functional", "rows": [{ "request_id": "{{s}}", "alias_id": "", "selected": true }], "functional": { "iterations": 1, "data_file": "", "delay_ms": 0, "persist_responses": false, "disable_logs": false, "stop_on_error": false, "keep_variable_values": true, "skip_stored_cookies": false, "save_cookies": false }, "environment_id": "" } }
      """
    Then the call should succeed
    And I save the response field "id" as "run"
    And a "runner:progress" event with the field "progress.live.steps.2.state" equal to "running" should have been emitted within 1000 ms
    And the last "runner:progress" event should contain the field "progress.live.steps.3.checks.0.label" equal to "campaign P"
    And the last "runner:progress" event should contain the field "progress.live.steps.3.checks.1.label" equal to "campaign E"
    And the last "runner:progress" event should contain the field "progress.live.steps.3.checks.2.label" equal to "excluded e"
    And a "runner:finished" event with the field "run_id" equal to "{{run}}" should have been emitted within 5000 ms

  @xen_028 @library_refreshed
  Scenario: The list is made again when a script starts, from the library an earlier script stored
    Given I call "VariableService.SaveTable" with
      """
      { "local_id": "{{Acme.local_id}}", "scope": "globals", "rows": [ { "key": "library", "initial_value": "pm.test('old', () => {});", "enabled": true } ] }
      """
    And the workspace file "acme/collections/live/inner/s.yaml" contains
      """
      xenon: 1
      kind: request
      id: {{s}}
      name: S
      method: GET
      url: "{{api}}/s"
      scripts:
        preRequest: |
          pm.globals.set("library", "pm.test('first', () => {}); pm.sendRequest('{{api}}/slow', () => { pm.test('second', () => {}); });");
        postResponse: |
          eval(pm.globals.get("library"));
      """
    And the "GET" requests to "/s" respond after 400ms
    And the "GET" requests to "/slow" respond after 1500ms
    When I call "RunnerService.Start" with
      """
      { "local_id": "{{Acme.local_id}}", "item_id": "{{live}}", "config": { "type": "functional", "rows": [{ "request_id": "{{s}}", "alias_id": "", "selected": true }], "functional": { "iterations": 1, "data_file": "", "delay_ms": 0, "persist_responses": false, "disable_logs": false, "stop_on_error": false, "keep_variable_values": true, "skip_stored_cookies": false, "save_cookies": false }, "environment_id": "" } }
      """
    Then the call should succeed
    And I save the response field "id" as "run"
    And a "runner:progress" event with the field "progress.live.steps.3.state" equal to "running" should have been emitted within 1000 ms
    And the last "runner:progress" event should contain the field "progress.live.steps.4.checks.0.label" equal to "old"
    And a "runner:progress" event with the field "progress.live.steps.4.checks.1.state" equal to "running" should have been emitted within 3000 ms
    And the last "runner:progress" event should contain the field "progress.live.steps.4.checks.0.label" equal to "first"
    And the last "runner:progress" event should contain the field "progress.live.steps.4.checks.0.state" equal to "passed"
    And the last "runner:progress" event should contain the field "progress.live.steps.4.checks.1.label" equal to "GET {{api}}/slow"
    And the last "runner:progress" event should contain the field "progress.live.steps.4.checks.2.label" equal to "second"
    And the last "runner:progress" event should contain the field "progress.live.steps.4.checks.2.state" equal to "waiting"
    And the last "runner:progress" event should contain the field "progress.live.steps.4.checks.2.expected" equal to "true"
    And a "runner:finished" event with the field "run_id" equal to "{{run}}" should have been emitted within 5000 ms

  @xen_028 @library_masked
  Scenario: A secret value in a listed name is masked before the check runs
    Given the keychain is available
    And I call "VariableService.SaveTable" with
      """
      { "local_id": "{{Acme.local_id}}", "scope": "globals", "rows": [ { "key": "api_key", "secret": true, "secret_value": "s3cr3t-key", "enabled": true } ] }
      """
    And the workspace file "acme/collections/live/inner/s.yaml" contains
      """
      xenon: 1
      kind: request
      id: {{s}}
      name: S
      method: GET
      url: "{{api}}/s"
      scripts:
        postResponse: |
          pm.test("uses " + pm.globals.get("api_key"), () => {});
          pm.sendRequest("{{api}}/slow?key=" + pm.globals.get("api_key"), () => {});
      """
    When I call "RunnerService.Start" with
      """
      { "local_id": "{{Acme.local_id}}", "item_id": "{{live}}", "config": { "type": "functional", "rows": [{ "request_id": "{{s}}", "alias_id": "", "selected": true }], "functional": { "iterations": 1, "data_file": "", "delay_ms": 0, "persist_responses": false, "disable_logs": false, "stop_on_error": false, "keep_variable_values": true, "skip_stored_cookies": false, "save_cookies": false }, "environment_id": "" } }
      """
    Then the call should succeed
    And I save the response field "id" as "run"
    And a "runner:progress" event with the field "progress.live.steps.2.state" equal to "running" should have been emitted within 1000 ms
    And the last "runner:progress" event should contain the field "progress.live.steps.3.checks.0.label" equal to "uses •••••"
    And the last "runner:progress" event should contain the field "progress.live.steps.3.checks.1.label" equal to "GET {{api}}/slow?key=•••••"
    And a "runner:finished" event with the field "run_id" equal to "{{run}}" should have been emitted within 5000 ms

  @masked
  Scenario: A secret value in a live check name is masked
    Given the keychain is available
    And I call "VariableService.SaveTable" with
      """
      { "local_id": "{{Acme.local_id}}", "scope": "globals", "rows": [ { "key": "api_key", "secret": true, "secret_value": "s3cr3t-key", "enabled": true } ] }
      """
    And the workspace file "acme/collections/live/inner/s.yaml" contains
      """
      xenon: 1
      kind: request
      id: {{s}}
      name: S
      method: GET
      url: "{{api}}/s"
      scripts:
        preRequest: |
          pm.test("uses " + pm.variables.get("api_key"), function () {});
          console.log("key is", pm.variables.get("api_key"));
      """
    When I call "RunnerService.Start" with
      """
      { "local_id": "{{Acme.local_id}}", "item_id": "{{live}}", "config": { "type": "functional", "rows": [{ "request_id": "{{s}}", "alias_id": "", "selected": true }], "functional": { "iterations": 1, "data_file": "", "delay_ms": 0, "persist_responses": false, "disable_logs": false, "stop_on_error": false, "keep_variable_values": true, "skip_stored_cookies": false, "save_cookies": false }, "environment_id": "" } }
      """
    Then the call should succeed
    And I save the response field "id" as "run"
    And a "runner:progress" event with the field "progress.live.steps.3.state" equal to "running" should have been emitted within 1000 ms
    And the last "runner:progress" event should contain the field "progress.live.steps.2.checks.0.label" equal to "uses •••••"
    And the last "runner:progress" event should contain the field "progress.live.console.1.summary" equal to "key is •••••"
    And a "runner:finished" event with the field "run_id" equal to "{{run}}" should have been emitted within 5000 ms

  @single_send_unchanged
  Scenario: A single send outside a run publishes no runner progress
    Given the workspace file "acme/collections/live/inner/s.yaml" contains
      """
      xenon: 1
      kind: request
      id: {{s}}
      name: S
      method: GET
      url: "{{api}}/s"
      scripts:
        preRequest: pm.test("single", function () {});
      """
    And the "GET" requests to "/s" respond after 0ms
    When I send the saved request "{{s}}" in the workspace "Acme"
    Then the "GET" request to "/s" should have been received 1 times
    And the event "runner:progress" should have been emitted 0 times
