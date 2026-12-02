#language: en
#utf-8

@all @xen_025 @variables @item_inspect_and_suggest
Feature: Inspecting and suggesting variables for a collection or folder's auth
  The Authorization tab of a collection or folder highlights and completes "{{name}}" like a
  request's. VariableService.InspectItem takes the item's draft auth and reports every reference of
  its active auth type with status, scope and masked value; VariableService.SuggestItem offers names
  for "{{" completion. Both resolve against the active environment, globals and the variables of the
  item and every collection/folder above it — only collections hold variables, so that is the
  collection that is, or contains, the item; another collection's variables never apply. Secret
  values are masked and never logged.

  Background:
    Given the workspace "Acme" exists
    And the keychain is available
    And the "billing" variable is set to "01JY0000000000000000000001"
    And the "invoices" variable is set to "01JY0000000000000000000002"
    And the "list" variable is set to "01JY0000000000000000000003"
    And the "other" variable is set to "01JY0000000000000000000004"
    And the "dev" variable is set to "01JY0000000000000000000010"
    And the workspace file "acme/workspace.yaml" contains
      """
      xenon: 1
      kind: workspace
      id: 01JY0000000000000000000000
      name: Acme
      order:
        - billing
        - other
      variables:
        - key: region
          value: eu-west-1
          enabled: true
          description: ""
      """
    And the workspace file "acme/collections/billing/collection.yaml" contains
      """
      xenon: 1
      kind: collection
      id: {{billing}}
      name: Billing
      auth:
        type: bearer
        bearer:
          token: "{{team_token}}"
      variables:
        - key: team_token
          value: t-1
          enabled: true
          description: ""
      """
    And the workspace file "acme/collections/billing/invoices/folder.yaml" contains
      """
      xenon: 1
      kind: folder
      id: {{invoices}}
      name: Invoices
      auth:
        type: inherit
      """
    And the workspace file "acme/collections/billing/invoices/list.yaml" contains
      """
      xenon: 1
      kind: request
      id: {{list}}
      name: List invoices
      method: GET
      url: "/invoices"
      auth:
        type: inherit
      """
    And the workspace file "acme/collections/other/collection.yaml" contains
      """
      xenon: 1
      kind: collection
      id: {{other}}
      name: Other
      variables:
        - key: other_only
          value: x
          enabled: true
          description: ""
      """
    And the workspace file "acme/environments/dev.yaml" contains
      """
      xenon: 1
      kind: environment
      id: {{dev}}
      name: dev
      variables:
        - key: token
          value: abc
          enabled: true
          description: ""
      """
    And I call "VariableService.AddVariable" with
      """
      { "local_id": "{{Acme.local_id}}", "scope": "collection:{{billing}}", "key": "col_secret", "value": "item-s3cr3t", "secret": true }
      """
    And I call "EnvironmentService.SetActive" with
      """
      { "local_id": "{{Acme.local_id}}", "id": "{{dev}}" }
      """

  @inspect @collection
  Scenario: A collection's auth resolves its own variables
    When I call "VariableService.InspectItem" with
      """
      { "local_id": "{{Acme.local_id}}", "item_id": "{{billing}}", "auth": { "type": "bearer", "bearer": { "token": "{{team_token}}" } } }
      """
    Then the call should succeed
    And the response should contain the field "references" array length equal to 1
    And the response should contain the field "references.0.field" equal to "auth.bearer.token"
    And the response should contain the field "references.0.name" equal to "team_token"
    And the response should contain the field "references.0.start" equal to "0"
    And the response should contain the field "references.0.end" equal to "14"
    And the response should contain the field "references.0.status" equal to "resolved"
    And the response should contain the field "references.0.scope" equal to "collection"
    And the response should contain the field "references.0.display_value" equal to "t-1"

  @inspect @folder
  Scenario: A folder's auth resolves the variables of the collection above it
    When I call "VariableService.InspectItem" with
      """
      { "local_id": "{{Acme.local_id}}", "item_id": "{{invoices}}", "auth": { "type": "bearer", "bearer": { "token": "{{team_token}}" } } }
      """
    Then the call should succeed
    And the response should contain the field "references.0.field" equal to "auth.bearer.token"
    And the response should contain the field "references.0.status" equal to "resolved"
    And the response should contain the field "references.0.scope" equal to "collection"
    And the response should contain the field "references.0.display_value" equal to "t-1"

  @inspect @isolation
  Scenario: Another collection's variables never resolve
    When I call "VariableService.InspectItem" with
      """
      { "local_id": "{{Acme.local_id}}", "item_id": "{{invoices}}", "auth": { "type": "bearer", "bearer": { "token": "{{other_only}}" } } }
      """
    Then the call should succeed
    And the response should contain the field "references.0.name" equal to "other_only"
    And the response should contain the field "references.0.status" equal to "unresolved"

  @inspect @scopes
  Scenario: The environment and globals apply to an item's auth
    When I call "VariableService.InspectItem" with
      """
      { "local_id": "{{Acme.local_id}}", "item_id": "{{billing}}", "auth": { "type": "basic", "basic": { "username": "{{token}}", "password": "{{region}}" } } }
      """
    Then the call should succeed
    And the response should contain the field "references" array length equal to 2
    And the response should contain the field "references.0.field" equal to "auth.basic.username"
    And the response should contain the field "references.0.scope" equal to "environment"
    And the response should contain the field "references.0.display_value" equal to "abc"
    And the response should contain the field "references.1.field" equal to "auth.basic.password"
    And the response should contain the field "references.1.scope" equal to "globals"
    And the response should contain the field "references.1.display_value" equal to "eu-west-1"

  @inspect @scopes
  Scenario: InspectItem names the variable tables the item can use
    When I call "VariableService.InspectItem" with
      """
      { "local_id": "{{Acme.local_id}}", "item_id": "{{invoices}}", "auth": { "type": "none" } }
      """
    Then the call should succeed
    And the response should contain the field "references" array length equal to 0
    And the response should contain the field "scopes" array length equal to 3
    And the response should contain the field "scopes.0.ref" equal to "env:{{dev}}"
    And the response should contain the field "scopes.1.ref" equal to "collection:{{billing}}"
    And the response should contain the field "scopes.2.ref" equal to "globals"

  @inspect @secrets
  Scenario: A secret variable in an item's auth is masked
    When I call "VariableService.InspectItem" with
      """
      { "local_id": "{{Acme.local_id}}", "item_id": "{{billing}}", "auth": { "type": "bearer", "bearer": { "token": "{{col_secret}}" } } }
      """
    Then the call should succeed
    And the response should contain the field "references.0.status" equal to "resolved"
    And the response should contain the field "references.0.secret" equal to "true"
    And the response should contain the field "references.0.display_value" equal to "•••••"
    And the response should not contain "item-s3cr3t"

  @inspect @oauth2
  Scenario: The OAuth 2.0 parameter rows of an item's auth are inspected
    When I call "VariableService.InspectItem" with
      """
      { "local_id": "{{Acme.local_id}}", "item_id": "{{billing}}", "auth": { "type": "oauth2", "oauth2": { "grant_type": "client_credentials", "token_request_params": [ { "key": "audience", "value": "{{team_token}}", "send_as": "request_body", "enabled": true } ] } } }
      """
    Then the call should succeed
    And the response should contain the field "references.0.field" equal to "auth.oauth2.tokenRequestParams.0.value"
    And the response should contain the field "references.0.status" equal to "resolved"

  @suggest
  Scenario: Suggestions for an item come from its collection, the environment and globals
    When I call "VariableService.SuggestItem" with
      """
      { "local_id": "{{Acme.local_id}}", "item_id": "{{invoices}}", "prefix": "te" }
      """
    Then the call should succeed
    And the response should contain the field "" array length equal to 1
    And the response should contain the field "0.name" equal to "team_token"
    And the response should contain the field "0.scope" equal to "collection"
    When I call "VariableService.SuggestItem" with
      """
      { "local_id": "{{Acme.local_id}}", "item_id": "{{invoices}}", "prefix": "other" }
      """
    Then the call should succeed
    And the response should contain the field "" array length equal to 0

  @suggest @secrets
  Scenario: Secret variables are suggested for an item without values
    When I call "VariableService.SuggestItem" with
      """
      { "local_id": "{{Acme.local_id}}", "item_id": "{{billing}}", "prefix": "col" }
      """
    Then the call should succeed
    And the response should contain the field "0.name" equal to "col_secret"
    And the response should contain the field "0.secret" equal to "true"
    And the response should not contain "item-s3cr3t"

  @inspect @suggest @logging
  Scenario: Secret auth text of an item is never logged
    Given the log output is captured
    When I call "VariableService.InspectItem" with
      """
      { "local_id": "{{Acme.local_id}}", "item_id": "{{billing}}", "auth": { "type": "basic", "basic": { "username": "ana", "password": "pa55-literal" } } }
      """
    Then the call should succeed
    When I call "VariableService.SuggestItem" with
      """
      { "local_id": "{{Acme.local_id}}", "item_id": "{{billing}}", "prefix": "te" }
      """
    Then the call should succeed
    And the log output should contain "{{billing}}"
    And the log output should not contain "pa55-literal"

  @inspect @performance
  Scenario: An item's auth with 200 occurrences is inspected in under 100 ms
    Given the "payload" variable is set to "{{team_token}}/{{token}}/{{col_secret}}/{{missing}}/{{region}}" repeated 40 times separated by ","
    And I call "VariableService.InspectItem" with
      """
      { "local_id": "{{Acme.local_id}}", "item_id": "{{billing}}", "auth": { "type": "bearer", "bearer": { "token": "{{payload}}" } } }
      """
    When I call "VariableService.InspectItem" with
      """
      { "local_id": "{{Acme.local_id}}", "item_id": "{{billing}}", "auth": { "type": "bearer", "bearer": { "token": "{{payload}}" } } }
      """
    Then the call should succeed
    And the last call should have taken less than 100 ms
    And the response should contain the field "references" array length equal to 200
    And the response should not contain "item-s3cr3t"

  @validation
  Scenario Outline: <method> rejects a blank <field>
    When I call "VariableService.<method>" with
      """
      <payload>
      """
    Then the call should fail with code "<code>"

    Examples:
      | method      | field    | code      | payload                                                                     |
      | InspectItem | item_id  | VAR-17400 | { "local_id": "{{Acme.local_id}}", "item_id": "", "auth": { "type": "none" } } |
      | InspectItem | local_id | VAR-17400 | { "local_id": "", "item_id": "{{billing}}", "auth": { "type": "none" } }       |
      | SuggestItem | item_id  | VAR-18400 | { "local_id": "{{Acme.local_id}}", "item_id": "", "prefix": "t" }              |
      | SuggestItem | local_id | VAR-18400 | { "local_id": "", "item_id": "{{billing}}", "prefix": "t" }                    |

  @not_found
  Scenario Outline: <method> for <case> fails with <code>
    When I call "VariableService.<method>" with
      """
      <payload>
      """
    Then the call should fail with code "<code>"

    Examples:
      | method      | case                   | code      | payload                                                                                       |
      | InspectItem | an unknown item        | TRE-30404 | { "local_id": "{{Acme.local_id}}", "item_id": "01JY0000000000000000000099", "auth": { "type": "none" } } |
      | InspectItem | a request              | TRE-03404 | { "local_id": "{{Acme.local_id}}", "item_id": "{{list}}", "auth": { "type": "none" } }                  |
      | SuggestItem | an unknown item        | TRE-30404 | { "local_id": "{{Acme.local_id}}", "item_id": "01JY0000000000000000000099", "prefix": "t" }              |
      | SuggestItem | a request              | TRE-03404 | { "local_id": "{{Acme.local_id}}", "item_id": "{{list}}", "prefix": "t" }                               |
      | InspectItem | an unknown workspace   | WKS-07404 | { "local_id": "01JY0000000000000000000098", "item_id": "{{billing}}", "auth": { "type": "none" } }                |
