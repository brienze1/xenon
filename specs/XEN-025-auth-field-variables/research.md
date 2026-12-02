# Research: Variables in the Authorization tab (XEN-025)

All findings verified against `origin/main` @ `12bba73` (2026-11-27). No open questions remain.

## R1 — Does sending resolve auth variables today?

- **Decision**: No send-path change. Add only two locking scenarios (API key in header and in query with environment
  variables in key and value).
- **Evidence**: `internal/application/service/resolve_request_variables.go` maps the whole request (including
  `Auth.MapText`, which walks Bearer, Basic, API key, OAuth 2.0 incl. parameter rows, AWS v4 and Digest) before sending.
  `test/integration/features/variables/resolution_fields.feature` already locks: env var in Bearer token → `Authorization:
  Bearer tok-123`; Basic username/password resolved before encoding; inherited collection auth resolved. API key with a
  variable is not locked (`features/auth/api_key.feature` uses literals only).
- **Alternatives**: re-locking Bearer/Basic — rejected, duplicates existing scenarios.

## R2 — Which auth fields does the inspection report?

- **Decision**: Extend the domain `TextFields` of each auth type so every field `MapText` resolves is reported, for the
  active type only (`Auth.TextFields` already switches on type). New fields are **appended after** the existing ones so
  existing indexes (`auth_types_test.go`, BDD `references.N`) stay valid.
- **Evidence** (`internal/domain/entity`):
  - `OAuth2Config.TextFields` reports 8 (authUrl, accessTokenUrl, refreshTokenUrl, clientId, clientSecret, username,
    password, scope); `MapText` also maps tokenName, redirectUri, state, codeVerifier, headerPrefix, audience, resource
    and the three parameter lists.
  - `AwsV4Auth.TextFields` reports accessKey, secretKey, sessionToken; `MapText` also maps region, service.
  - `DigestAuth.TextFields` reports username, password; `MapText` also maps realm, nonce, opaque, nonceCount, clientNonce.
  - Bearer, Basic, API key already report every field.
- **Field names** (`fieldName` joins with `.`; existing names are camelCase): appended names are
  `auth.oauth2.tokenName`, `auth.oauth2.redirectUri`, `auth.oauth2.state`, `auth.oauth2.codeVerifier`,
  `auth.oauth2.headerPrefix`, `auth.oauth2.audience`, `auth.oauth2.resource`,
  `auth.oauth2.authRequestParams.<i>.key|value`, `auth.oauth2.tokenRequestParams.<i>.key|value`,
  `auth.oauth2.refreshRequestParams.<i>.key|value`; `auth.awsv4.region`, `auth.awsv4.service`; `auth.digest.realm`,
  `auth.digest.nonce`, `auth.digest.nonceCount`, `auth.digest.clientNonce`, `auth.digest.opaque`.
- Parameter rows are reported whether enabled or not (same as `keyValueFields` for params/headers — the existing scenario
  "Key/value tables, auth and body are inspected field by field" inspects a disabled header).

## R3 — Collection/folder scope

- **Decision**: New `VariableService.InspectItem` / `VariableService.SuggestItem` bindings. The scope chain is
  `FindAncestors(itemId)` + `FindContainer(itemId)` passed to the existing `requestVariables.loadChain`, so the item sees
  exactly what a request directly inside it sees.
- **Evidence**: `BuildVariableContext` uses only the **root** collection's `OwnVariables()`; `Collection.OwnVariables()`
  returns none for folders; `oauth_owners.go` already builds `append(ancestors, *container)` for a container owner and
  `loadChain`s it. `FindContainer` returns `TRE-30404` for an unknown id and `TRE-03404` for a request id.
- **Alternatives**: (a) reuse `Inspect` with a fake request whose id is the item — rejected: `IsSavedRequestID`/ancestor
  lookup excludes the item itself, so a collection would not see its own variables. (b) add `item_id` to the existing
  DTOs — rejected: mixes two scope rules in one controller path; separate DTOs keep validation explicit.

## R4 — Frontend boundaries

- **Decision**:
  - `features/auth` receives variable support through a prop `variables: AuthFieldVariables`
    (`decorationsOf(field)`, `completionSource`), defined in `features/auth/model.ts` using the shared editor types.
    Composition happens in `app/layout/RequestAuth.tsx` (from `useVariableEditing(tabId)`) and `app/layout/ItemAuth.tsx`
    (from a new `app/layout/use-item-variable-editing.ts`).
  - `selectIn` is not passed: "Move to secret variable" only supports URL/table rows/path variables
    (`draft-fields.ts` `fieldText`), and is out of scope.
  - The hover card: `VariableCard` (request-builder) is decoupled from `tabId` — it takes the `inspection`, an
    `onChanged` callback and whether to show the "Variables in request →" link. `RequestBuilder` passes its tab's;
    `ItemAuth` (in `app/`, which may import any feature) wraps the editor in `DecorationCardContext` with the item's.
  - Item inspection state lives in `features/item-settings/store.ts` (`ItemEntry.inspection`, `inspect`, `suggest`,
    `refreshInspections`), calling new `platform/services/variables.ts` wrappers.
  - `app/bootstrap.ts` calls `useItemSettingsStore.getState().refreshInspections()` wherever it refreshes request
    inspections today (variables changed, vault status changed, active environment changed).
- **Evidence**: frontend-architecture SKILL import table — a feature may import another feature's `store.ts` only; `app/`
  may import any feature; `shared/` imports nothing outside `shared/`. `useVariableEditing` lives in
  `features/request-builder/hooks`, so `features/auth` cannot import it. The request Authorization tab is rendered inside
  `RequestBuilder`'s `DecorationCardContext` (`RequestBuilder.tsx` → `RequestTabs auth={auth}`), so request/alias/example
  tabs already get the card.

## R5 — Masked editor

- **Decision**: `shared/ui/single-line-editor/SingleLineEditor.tsx` gains a `masked` prop; masking ranges come from a
  pure function `shared/ui/single-line-editor/masked-ranges.ts` (`maskedRanges(text, cursor)`): every character outside
  a complete `{{…}}` reference, except an open `{{name` that ends at the cursor, is replaced by a `•` widget (CodeMirror
  replace decorations — the document keeps the real text, so `onChange`, completion and decorations are unaffected).
  While masked, `copy` and `cut` DOM events are prevented. A new `shared/ui/secret-editor/SecretEditor.tsx` composes
  `SingleLineEditor` + an `IconButton` reveal toggle labelled `Show <label>` / `Hide <label>` (`aria-pressed`), local
  state starting masked on every mount.
- **Rationale**: user decisions (spec Clarifications); keeps one editor implementation.
- **Alternatives**: native `<input type=password>` overlay — rejected, cannot highlight parts of the text.

## R6 — Refresh timing

- **Decision**: item inspection is debounced with the request builder's exported `INSPECT_DELAY_MS` (120 ms,
  `features/request-builder/store.ts`; importing another feature's `store.ts` is allowed). Triggered when `open`/`load`
  finishes and on `edit` patches that contain `auth`; results are dropped if the item's auth draft changed meanwhile or the
  workspace switched (same guard as the request builder's `inspect`).
