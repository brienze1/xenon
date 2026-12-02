# Data Model: Variables in the Authorization tab (XEN-025)

No stored data changes: workspace YAML, exports and app-data files are untouched (FR-012). The changes are in what the
inspection reports and in two new read-only calls.

## Auth text fields (domain, `internal/domain/entity`)

`TextField{Name, Text}` — one inspectable string. `Auth.TextFields(prefix)` returns the fields of the **active type
only**. After this feature, per type (existing fields first, in today's order; new ones appended — **bold**):

| Type | Field names (prefix `auth`) |
|------|-----------------------------|
| bearer | `auth.bearer.token` |
| basic | `auth.basic.username`, `auth.basic.password` |
| apikey | `auth.apikey.key`, `auth.apikey.value` |
| oauth2 | `auth.oauth2.authUrl`, `.accessTokenUrl`, `.refreshTokenUrl`, `.clientId`, `.clientSecret`, `.username`, `.password`, `.scope`, **`.tokenName`, `.redirectUri`, `.state`, `.codeVerifier`, `.headerPrefix`, `.audience`, `.resource`, `.authRequestParams.<i>.key`, `.authRequestParams.<i>.value`, `.tokenRequestParams.<i>.key`, `.tokenRequestParams.<i>.value`, `.refreshRequestParams.<i>.key`, `.refreshRequestParams.<i>.value`** |
| awsv4 | `auth.awsv4.accessKey`, `.secretKey`, `.sessionToken`, **`.region`, `.service`** |
| digest | `auth.digest.username`, `.password`, **`.realm`, `.nonce`, `.nonceCount`, `.clientNonce`, `.opaque`** |
| inherit / none / unsupported | none |

Parameter rows: every row, enabled or not, in list order; `<i>` is the 0-based index in its list (all `key` and
`value` of row 0, then row 1, …).

For a collection/folder the same names are used (prefix `auth`), so the frontend's `decorationsOf('auth.bearer.token')`
works identically on request and item tabs.

## Item variable scope (application)

`requestScopes` built by `requestVariables.loadChain(ctx, localId, root, chain)` where
`chain = FindAncestors(itemId) ++ [FindContainer(itemId)]`. Effective layers: active environment (if any) → root
collection of the chain (its own variables) → globals. Folders contribute no variables (`OwnVariables()` is empty).

## Frontend state

- `ItemEntry.inspection: VariableInspection | null` (features/item-settings) — the last inspection of the item's auth
  draft; `null` until the first answer. Cleared with the entry on `drop`/`reset`.
- `AuthFieldVariables` (features/auth/model.ts): `{ decorationsOf(field: string): readonly EditorDecoration[] | undefined;
  completionSource: CompletionSource }`. Optional on `AuthEditor` (absent → no highlighting, no completion; used by
  component tests and any host without a scope).
- `SecretEditor` local state: `revealed: boolean`, initial `false` on every mount.

## Validation rules

- `InspectItemVariables`: `local_id` required, not blank; `item_id` required, not blank → `VAR-17400`.
- `SuggestItemVariables`: `local_id` required, not blank; `item_id` required, not blank → `VAR-18400`.
- Unknown `item_id` → `TRE-30404`; a request's id → `TRE-03404` (both from `FindContainer`).
- Unregistered `local_id` → `WKS-07404` (registry, same as `Inspect`/`Suggest`).
