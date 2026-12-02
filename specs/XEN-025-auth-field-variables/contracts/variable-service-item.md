# Contract: VariableService item inspection (Wails bindings)

Two new methods on the `VariableService` binding (`internal/infra/server/binding/variable.go`). Both are read-only.
Responses reuse the existing DTOs, so secret masking, statuses and offsets are identical to `Inspect` / `Suggest`.

## `VariableService.InspectItem`

Request (`dto.InspectItemVariables`):

```json
{
  "local_id": "<workspace local id>",
  "item_id": "<collection or folder id>",
  "auth": { "type": "bearer", "bearer": { "token": "{{team_token}}" } }
}
```

- `auth` is the item's **draft** auth (same `dto.Auth` shape as `request.auth`), so unsaved edits are highlighted.
- Response: `dto.VariableInspection` — `references[]` (`field`, `start`, `end`, `name`, `status`, `scope`, `secret`,
  `display_value`), `variables[]`, `scopes[]`. Only fields of the active auth type are reported, with the names of
  [data-model.md](../data-model.md). Scope chain: active environment, the root collection of `ancestors + item`, globals.
- Logging: `{local_id, item_id, auth: <redacted entity.Auth LogValue>}`; no secret field text (token, password, secret key, session token, client secret, API key value) reaches the log.
- Errors: `VAR-17400` (validation: blank `local_id` or `item_id`), `WKS-07404` (unregistered workspace), `TRE-30404`
  (unknown item), `TRE-03404` (the id is a request).

## `VariableService.SuggestItem`

Request (`dto.SuggestItemVariables`):

```json
{ "local_id": "<workspace local id>", "item_id": "<collection or folder id>", "prefix": "te" }
```

- Response: `dto.VariableSuggestionList` — same order and limits as `Suggest` (user variables strongest scope first,
  case-insensitive prefix, secrets without values, then unshadowed dynamic variables, at most 50).
- Errors: `VAR-18400`, `WKS-07404`, `TRE-30404`, `TRE-03404`.

## Existing `VariableService.Inspect` (changed output only)

For a request whose active auth type is OAuth 2.0, AWS Signature or Digest, `references` now also include the appended
fields listed in [data-model.md](../data-model.md). Existing fields keep their names and relative order.

## Frontend wrappers (`frontend/src/platform/services/variables.ts`)

- `inspectItemVariables(localId: string, itemId: string, auth: RequestAuth): Promise<VariableInspection>` — maps with
  `toAuthDto` / `toVariableInspection`.
- `suggestItemVariables(localId: string, itemId: string, prefix: string): Promise<VariableSuggestion[]>`.
