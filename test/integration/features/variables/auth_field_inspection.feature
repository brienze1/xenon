#language: en
#utf-8

@all @xen_025 @variables @auth_field_inspection
Feature: Every auth field the sender resolves is inspected
  The Authorization tab highlights "{{name}}" in every free-text auth field, so VariableService.Inspect
  must report a reference in every field the send-time resolver maps for the active auth type:
  OAuth 2.0 token name, callback URL, state, code verifier, header prefix, audience, resource and
  the key and value of every auth, token and refresh request parameter row (enabled or not); AWS
  Signature region and service; Digest realm, nonce, nonce count, client nonce and opaque. Fields
  of an auth type that is not active are never reported.

  Background:
    Given the workspace "Acme" exists
    And the workspace file "acme/workspace.yaml" contains
      """
      xenon: 1
      kind: workspace
      id: 01JX0000000000000000000000
      name: Acme
      variables:
        - key: user
          value: luis
          enabled: true
          description: ""
      """

  @inspect @oauth2
  Scenario Outline: The OAuth 2.0 <field> is inspected
    When I call "VariableService.Inspect" with
      """
      { "local_id": "{{Acme.local_id}}", "request": { "method": "GET", "url": "/x", "auth": { "type": "oauth2", "oauth2": { "grant_type": "authorization_code", "<json>": "{{user}}" } } } }
      """
    Then the call should succeed
    And the response should contain the field "references" array length equal to 1
    And the response should contain the field "references.0.field" equal to "auth.oauth2.<field>"
    And the response should contain the field "references.0.status" equal to "resolved"
    And the response should contain the field "references.0.display_value" equal to "luis"

    Examples:
      | field        | json          |
      | tokenName    | token_name    |
      | redirectUri  | redirect_uri  |
      | state        | state         |
      | codeVerifier | code_verifier |
      | headerPrefix | header_prefix |
      | audience     | audience      |
      | resource     | resource      |

  @inspect @oauth2 @params
  Scenario: Every OAuth 2.0 parameter row is inspected by list, index, key and value
    When I call "VariableService.Inspect" with
      """
      {
        "local_id": "{{Acme.local_id}}",
        "request": {
          "method": "GET",
          "url": "/x",
          "auth": {
            "type": "oauth2",
            "oauth2": {
              "grant_type": "authorization_code",
              "auth_request_params": [ { "key": "{{user}}", "value": "plain", "send_as": "request_url", "enabled": true } ],
              "token_request_params": [
                { "key": "first", "value": "plain", "send_as": "request_body", "enabled": true },
                { "key": "second", "value": "{{user}}", "send_as": "request_header", "enabled": false }
              ],
              "refresh_request_params": [ { "key": "kept", "value": "{{user}}", "send_as": "request_body", "enabled": true } ]
            }
          }
        }
      }
      """
    Then the call should succeed
    And the response should contain the field "references" array length equal to 3
    And the response field "references" should contain an item with "field" equal to "auth.oauth2.authRequestParams.0.key" and "status" equal to "resolved"
    And the response field "references" should contain an item with "field" equal to "auth.oauth2.tokenRequestParams.1.value" and "status" equal to "resolved"
    And the response field "references" should contain an item with "field" equal to "auth.oauth2.refreshRequestParams.0.value" and "status" equal to "resolved"

  @inspect @awsv4
  Scenario Outline: The AWS Signature <field> is inspected
    When I call "VariableService.Inspect" with
      """
      { "local_id": "{{Acme.local_id}}", "request": { "method": "GET", "url": "/x", "auth": { "type": "awsv4", "awsv4": { "<field>": "{{user}}" } } } }
      """
    Then the call should succeed
    And the response should contain the field "references" array length equal to 1
    And the response should contain the field "references.0.field" equal to "auth.awsv4.<field>"
    And the response should contain the field "references.0.status" equal to "resolved"

    Examples:
      | field   |
      | region  |
      | service |

  @inspect @digest
  Scenario Outline: The Digest <field> is inspected
    When I call "VariableService.Inspect" with
      """
      { "local_id": "{{Acme.local_id}}", "request": { "method": "GET", "url": "/x", "auth": { "type": "digest", "digest": { "<json>": "{{user}}" } } } }
      """
    Then the call should succeed
    And the response should contain the field "references" array length equal to 1
    And the response should contain the field "references.0.field" equal to "auth.digest.<field>"
    And the response should contain the field "references.0.status" equal to "resolved"

    Examples:
      | field       | json         |
      | realm       | realm        |
      | nonce       | nonce        |
      | nonceCount  | nonce_count  |
      | clientNonce | client_nonce |
      | opaque      | opaque       |

  @inspect @offsets
  Scenario: A reference inside a newly inspected field carries its offsets
    When I call "VariableService.Inspect" with
      """
      { "local_id": "{{Acme.local_id}}", "request": { "method": "GET", "url": "/x", "auth": { "type": "awsv4", "awsv4": { "region": "x{{user}}" } } } }
      """
    Then the call should succeed
    And the response should contain the field "references.0.field" equal to "auth.awsv4.region"
    And the response should contain the field "references.0.start" equal to "1"
    And the response should contain the field "references.0.end" equal to "9"

  @inspect @active_type
  Scenario: Only the fields of the active auth type are inspected
    When I call "VariableService.Inspect" with
      """
      {
        "local_id": "{{Acme.local_id}}",
        "request": {
          "method": "GET",
          "url": "/x",
          "auth": {
            "type": "digest",
            "bearer": { "token": "{{hidden_bearer}}" },
            "awsv4": { "region": "{{hidden_region}}" },
            "oauth2": { "token_name": "{{hidden_oauth}}" },
            "digest": { "realm": "{{user}}" }
          }
        }
      }
      """
    Then the call should succeed
    And the response should contain the field "references" array length equal to 1
    And the response should contain the field "references.0.field" equal to "auth.digest.realm"
    And the response should not contain "hidden_bearer"
    And the response should not contain "hidden_region"
    And the response should not contain "hidden_oauth"
