# Contract: Authorization tab fields (UI)

## Field → inspection name → editor

| Auth type | Visible label | Field name | Editor |
|-----------|---------------|------------|--------|
| Bearer | Token | `auth.bearer.token` | plain |
| Basic | Username / Password | `auth.basic.username` / `auth.basic.password` | plain / **masked** |
| API key | Key / Value | `auth.apikey.key` / `auth.apikey.value` | plain |
| OAuth 2.0 | Token name, Callback URL, Auth URL, Access token URL, Client ID, Username, Code verifier, Scope, State, Header prefix, Refresh token URL, Audience, Resource | `auth.oauth2.tokenName`, `.redirectUri`, `.authUrl`, `.accessTokenUrl`, `.clientId`, `.username`, `.codeVerifier`, `.scope`, `.state`, `.headerPrefix`, `.refreshTokenUrl`, `.audience`, `.resource` | plain |
| OAuth 2.0 | Client secret, Password | `auth.oauth2.clientSecret`, `auth.oauth2.password` | **masked** |
| OAuth 2.0 | `<Auth request|Token request|Refresh request> key N` / `value N` | `auth.oauth2.<authRequestParams|tokenRequestParams|refreshRequestParams>.<N-1>.key|value` | plain |
| AWS Signature | Access key, AWS region, Service name | `auth.awsv4.accessKey`, `.region`, `.service` | plain |
| AWS Signature | Secret key, Session token | `auth.awsv4.secretKey`, `.sessionToken` | **masked** |
| Digest | Username, Realm, Nonce, Nonce count, Client nonce, Opaque | `auth.digest.username`, `.realm`, `.nonce`, `.nonceCount`, `.clientNonce`, `.opaque` | plain |
| Digest | Password | `auth.digest.password` | **masked** |

- Every editor is a single-line variable editor (`SingleLineEditor`) whose accessible name is the visible label
  (FR-013); placeholders stay as today.
- Each editor gets `decorations = variables?.decorationsOf(<field name>)` and `completionSource = variables?.completionSource`.

## Masked editor (`SecretEditor`)

- Renders `SingleLineEditor masked` + a toggle button, accessible name `Show <label>` while masked and `Hide <label>`
  while revealed, `aria-pressed` = revealed.
- Masked rendering: `maskedRanges(text, cursor)` returns the ranges shown as `•` (one `•` per UTF-16 unit):
  everything outside complete references (backend grammar `\{\{([^{}]*?)\}\}`), minus the open reference that ends at
  the cursor (the last `{{` before the cursor with no `{`/`}` between it and the cursor — the same rule as
  `variableCompletionQuery`).
  Examples: `pa55{{suffix}}` → mask `[0,4)`; `pa55{{su` with cursor at 8 → mask `[0,4)`; `pa55{{su` with cursor at 2 →
  mask `[0,8)`; `{{a}}x{{b}}` → mask `[5,6)`; `` (empty) → none.
- While masked, `copy`, `cut` and `dragstart` events are cancelled (clipboard untouched, text unchanged, no drag-out).
  While revealed: normal. Masked characters are replaced in the DOM, so neither the rendered nor the accessible text
  contains them.
- Tab moves focus field → its reveal toggle → next field (no tab characters are inserted).
- Starts masked on every mount; reveal state is not stored.

## Hosts

- Request / alias / example Authorization tab (`app/layout/RequestAuth.tsx`): `variables` from `useVariableEditing(tabId)`;
  card from the surrounding `RequestBuilder` `DecorationCardContext`.
- Collection / folder Authorization tab (`app/layout/ItemAuth.tsx`): `variables` from `useItemVariableEditing(itemId)`;
  wrapped in a `DecorationCardContext` rendering `VariableCard` with the item's inspection, `onChanged = inspect(itemId)`,
  and no "Variables in request →" link.
