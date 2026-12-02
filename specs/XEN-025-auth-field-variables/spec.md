# Feature Specification: Variables in the Authorization tab

**Feature Branch**: `xen-025`

**Created**: 2026-11-27

**Status**: Draft

**Input**: GitHub issue #42 — "XEN-025 Environment variables in the Authorization tab: highlight, autocomplete and resolve like the other request fields"

## Background

On a request whose Authorization tab uses **Bearer token** with Token `{{firebase_id_token}}`, the URL bar shows
`{{financeUrl}}` highlighted as a resolved variable, but the Token field shows `{{firebase_id_token}}` as plain text:
no resolved/unresolved colour, no hover card with the value and its scope, and no `{{` autocomplete. The user cannot tell
from the tab whether the variable exists in the active environment, nor pick it from a list.

Sending is not broken: every auth field is already resolved against the active environment and the rest of the scope
chain before the request goes out (locked today by the variable-resolution scenarios for Bearer token, Basic auth and
inherited collection auth). The gap is that the Authorization tab's fields are plain text boxes that are not connected
to the variable inspection and suggestion every other request field uses, that the inspection itself skips many auth
fields, and that collection/folder tabs have no variable inspection or suggestion at all.

## Clarifications

### Session 2026-11-27

- Q: How do password/secret auth fields behave once they get variable support? → A: Masked variable editor — literal characters render as `•`, `{{var}}` references render in clear with highlight, completion and card; an eye toggle reveals the literal text.
- Q: What does a collection/folder Authorization tab resolve its variables against? → A: The active environment, globals, and the variables of that collection/folder plus every collection/folder above it.
- Q: In a masked field, how does an unfinished reference (`pa55{{su`, no closing `}}`) render while typing? → A: The open reference from `{{` to the cursor renders in clear; everything else outside complete references stays `•`.
- Q: In a masked field, what do copy/cut do while masked? → A: Nothing (blocked, like a native password input); they work normally while revealed.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - See and pick variables in a request's auth fields (Priority: P1)

A user editing a request's Authorization tab sees every `{{variable}}` in the auth fields coloured by its state
(resolved, unresolved, secret, dynamic) exactly as in the URL bar, can hover/click it to see its value and scope and edit
it, and gets the same `{{` completion list.

**Why this priority**: This is the reported defect — the user cannot tell whether a token variable exists and cannot pick
it from a list. Bearer token is the most common auth type.

**Independent Test**: Open a request with Bearer token `{{token}}` while an environment defines `token`; the Token field
shows `{{token}}` highlighted as resolved, hovering shows the value and "Environment: <name>", and typing `{{to` offers
`token`.

**Acceptance Scenarios**:

1. **Given** the active environment defines `token = abc` and a request has Bearer token `{{token}}`, **When** the user
   opens its Authorization tab, **Then** `{{token}}` in the Token field is marked resolved and its hover shows `abc` and
   the environment it comes from.
2. **Given** a request has Bearer token `{{missing}}` and no scope defines `missing`, **When** the user opens the
   Authorization tab, **Then** `{{missing}}` is marked unresolved, and clicking it opens the card to add the variable.
3. **Given** the active environment defines `token`, **When** the user types `{{to` in the Token field, **Then** a
   completion list offers `token` with its scope, and choosing it writes `{{token}}`.
4. **Given** a request uses Basic auth, API key, OAuth 2.0, AWS Signature or Digest auth, **When** the user opens the
   Authorization tab, **Then** every free-text field of that auth type (listed in FR-002) highlights, completes and opens
   the card exactly as the Token field does.
5. **Given** a request alias or a saved example is open, **When** the user opens its Authorization tab, **Then** the auth
   fields behave as in scenarios 1–4, resolved against the alias's / example's own request scope chain and environment.
6. **Given** the user edits a variable's value from the card opened in an auth field, **When** the card is saved,
   **Then** the highlight and hover of every field using that variable update without re-opening the tab.

---

### User Story 2 - Secret auth fields stay masked while showing variables (Priority: P1)

A user typing a password or secret into an auth field still sees the literal characters masked, but any `{{variable}}`
reference in it is shown in clear, highlighted, completable and hoverable; an eye toggle reveals the literal text.

**Why this priority**: Without it, enabling highlighting on secret fields would either expose typed secrets or leave the
most sensitive fields without variable support (decided by the user: masked variable editor).

**Independent Test**: Type `pa55{{suffix}}` into the Basic auth Password field; the field shows `••••{{suffix}}` with
`{{suffix}}` highlighted; the eye toggle shows `pa55{{suffix}}`; toggling back masks it again.

**Acceptance Scenarios**:

1. **Given** a Basic auth Password of `pa55{{suffix}}`, **When** the tab is shown, **Then** the four literal characters
   render as `•` and `{{suffix}}` renders in clear with its variable state.
2. **Given** the masked field, **When** the user activates the field's reveal toggle, **Then** the literal text is shown in
   clear; activating it again masks it; a freshly opened tab always starts masked.
3. **Given** `{{suffix}}` refers to a secret variable, **When** the user hovers it, **Then** the card shows the value
   masked (as everywhere else), never in clear.
4. **Given** the masked field, **When** the user types `{{su`, **Then** the open reference `{{su` renders in clear (the
   rest stays masked) and the completion list is offered as in any other field, listing secret variables without their
   values.
5. **Given** the masked field with the reveal toggle off, **When** the user selects text and copies or cuts it, **Then**
   nothing is placed on the clipboard and the text is unchanged; with the toggle on, copy and cut work normally.
6. The masked behaviour applies to exactly these fields: Basic password; Digest password; AWS secret key; AWS session
   token; OAuth 2.0 client secret; OAuth 2.0 password.

---

### User Story 3 - Variables in collection and folder auth (Priority: P2)

A user editing the Authorization tab of a collection or folder gets the same highlighting, completion and card, with
variables resolved against the active environment, globals, and the variables of that collection/folder plus every
collection/folder above it.

**Why this priority**: Shared auth usually lives on the collection; without this the most reused token field still has
no variable feedback. Ranked after the request tab because it needs a new inspection scope.

**Independent Test**: Give a collection the variable `team_token` and Bearer auth `{{team_token}}`; open the collection's
Authorization tab; `{{team_token}}` is resolved with scope "Collection"; typing `{{te` offers `team_token`.

**Acceptance Scenarios**:

1. **Given** a collection defines `team_token` and has Bearer auth `{{team_token}}`, **When** the collection's
   Authorization tab is open, **Then** `{{team_token}}` is resolved and its hover names the collection scope.
2. **Given** a folder inside that collection has Bearer auth `{{team_token}}`, **When** the folder's Authorization tab is
   open, **Then** `{{team_token}}` resolves from the collection above it.
3. **Given** the folder's auth uses a variable defined only in another collection, **When** the folder's tab is open,
   **Then** that variable is unresolved and is not offered by completion.
4. **Given** the active environment changes, **When** the collection's Authorization tab is visible, **Then** the
   highlights update to the new environment.
5. **Given** the user opens the card of a variable in a collection/folder auth field, **When** they edit or add it,
   **Then** the change is saved to the chosen scope and the highlights update.

---

### User Story 4 - What you see is what is sent (Priority: P2)

Every `{{variable}}` in any auth field is resolved on send against the active environment and the rest of the scope chain,
and the outgoing `Authorization` header, API key header or API key query parameter carries the resolved value.

**Why this priority**: Already true for Bearer, Basic and inherited collection auth; this story locks API key in header and
in query with an environment variable so the highlight shown in the tab is guaranteed to match what goes out.

**Independent Test**: With `api_key = k3y` in the active environment and API key auth `X-Api-Key: {{api_key}}` in header,
send; the target receives `X-Api-Key: k3y`. Repeat with "Query params"; the target receives `?X-Api-Key=k3y`.

**Acceptance Scenarios**:

1. **Given** the active environment defines `api_key_name = X-Api-Key` and `api_key = k3y`, and API key auth with key
   `{{api_key_name}}`, value `{{api_key}}`, added to Header, **When** the request is sent, **Then** the target receives the
   header `X-Api-Key: k3y`.
2. **Given** the same auth added to Query params, **When** the request is sent, **Then** the target receives the query
   parameter `X-Api-Key=k3y`.

---

### Edge Cases

- **Auth type switched**: switching auth type only shows the fields of the new type; references are reported for the
  active type's fields only (as today), so a hidden type's stale `{{x}}` never colours or warns.
- **Inherit / No auth / Unsupported**: these types have no free-text fields; nothing to highlight.
- **Inherited auth on a request**: a request set to "Inherit" keeps showing the inheritance note; the inherited
  ancestor's fields are edited and highlighted on that ancestor's own tab.
- **Fields hidden by the OAuth 2.0 grant** (e.g. Auth URL under Client Credentials, Username/Password outside Password
  Credentials): they are not rendered, so they show nothing; their stored values are still inspected and resolved as
  today.
- **Nested variables**: a value that itself contains `{{other}}` follows the existing nested-usage rules — the card lists
  it; resolution follows the existing pass limit.
- **Dynamic variables** (`{{$guid}}` etc.): shown as dynamic, no card, generated at send — same as other fields.
- **Locked vault / secret with no value on this machine**: shown with the existing "locked secret" / "missing secret"
  states and tooltips.
- **Unsaved request / no workspace**: an unsaved request tab uses the active environment and globals only (no ancestors),
  as the URL bar does today.
- **Pasted line breaks**: auth fields are single-line; pasted line breaks become spaces, as in the URL bar.
- **Masked field with only literal text**: renders entirely as `•`; no reference, nothing highlighted.
- **Masked field reveal state**: per field, per mount; switching tabs or auth type re-masks it.
- **Masked field, unfinished reference**: only the open `{{name` that ends at the cursor renders in clear; an unclosed
  `{{` elsewhere in the text (not at the cursor) stays masked.
- **Unsaved variable edits**: highlights and hovers reflect the saved variable tables (as the request tabs do today);
  an unsaved edit in a collection's Variables tab shows once it is saved.
- **Workspace switch**: an answer that arrives after the workspace switched, or after the auth text changed again, is
  discarded; highlights never mix two workspaces or two versions of the text.
- **OAuth 2.0 extra parameter rows**: each row's key and value highlight independently; adding/removing rows keeps the
  highlights aligned with their rows.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Every free-text field of the Authorization tab MUST show `{{variable}}` references with the same four states
  as the URL, Params, Headers and Body fields (resolved, secret, dynamic, unresolved — including the missing/locked secret
  variants), the same hover text, and the same click/hover variable card with quick edit / add.
- **FR-002**: The fields covered are exactly: Bearer token; Basic username, password; API key key, value; OAuth 2.0 token
  name, callback URL, auth URL, access token URL, refresh token URL, client ID, client secret, username, password, code
  verifier, scope, state, header prefix, audience, resource, and the key and value of every auth-request, token-request
  and refresh-request parameter row; AWS Signature access key, secret key, session token, region, service name; Digest
  username, password, realm, nonce, nonce count, client nonce, opaque. Selects and checkboxes are not covered.
- **FR-003**: Typing `{{` followed by a prefix in any covered field MUST offer the same completion list as the URL bar,
  drawn from the scopes that field resolves against (FR-007/FR-008), strongest scope first, secret variables listed
  without values, dynamic variables after user variables; choosing one MUST complete the reference.
- **FR-004**: The variable inspection MUST report the references of every field listed in FR-002 for the active auth type
  — including the fields it skips today (OAuth 2.0 token name, callback URL, code verifier, state, header prefix,
  audience, resource and all parameter rows; AWS region and service; Digest realm, nonce, nonce count, client nonce,
  opaque) — and only for the active auth type.
- **FR-005**: The masked fields (Basic password; Digest password; AWS secret key; AWS session token; OAuth 2.0 client
  secret; OAuth 2.0 password) MUST render every character outside a `{{…}}` reference as `•`, render references in
  clear with FR-001's states, and offer FR-003's completion. The masked characters MUST NOT be present in the field's
  rendered text or accessible text (assistive technology reads the `•` characters, not the secret).
- **FR-006**: Each masked field MUST have a reveal toggle (an accessible, labelled button) that shows the literal text in
  clear while on; every masked field starts masked whenever it is mounted.
- **FR-006a**: While a masked field is masked, an unfinished reference that ends at the cursor (the last `{{` before the
  cursor, followed by characters other than `{`/`}` up to the cursor, with no closing `}}`) MUST render in clear — the
  same text the `{{` completion is matching; any other unclosed `{{` stays masked.
- **FR-006b**: While a masked field is masked, copy and cut MUST place nothing on the clipboard and leave the text
  unchanged, and selected text MUST NOT be draggable out of the field; while revealed they behave normally.
- **FR-007**: On a request, alias or example tab, auth-field variables MUST resolve against the same scopes as the URL bar
  of that tab: the active environment, globals, and the variables of every collection/folder containing the request (none
  for an unsaved request).
- **FR-008**: On a collection or folder tab, auth-field variables MUST resolve against the active environment, globals,
  and the variables of that collection/folder and of every collection/folder above it — not those of sibling or child
  items, nor of another collection. Only collections hold variables (folders have none), so in practice this is the
  variables of the collection that is, or contains, the item — the same collection scope a request inside it sees.
- **FR-009**: Highlights MUST refresh after edits to the field (with the same debounce as the URL bar), after a variable is
  changed from a card, and when the active environment changes.
- **FR-010**: Secret values MUST never appear in clear in the auth fields, their hovers, cards, or completion list;
  masking follows the existing secret-variable rules. Backend logs of the new collection/folder inspection and
  suggestion calls MUST carry only the workspace and item ids and the existing redacted auth log form — never the
  text of a secret auth field (token, password, secret key, session token, client secret, API key value). The inspection and suggestion results for collection/folder tabs
  MUST mask secret values exactly as the request inspection does.
- **FR-011**: Sending MUST keep resolving every auth field against the scope chain; the API key header and API key query
  parameter MUST carry the resolved key and value (locked by new scenarios; Bearer, Basic and inherited collection auth
  are already locked).
- **FR-012**: Editing an auth field MUST keep its current saving behaviour (request draft / item settings); this feature
  changes only how the fields are displayed and assisted, not what is stored.
- **FR-013a**: The Tab key MUST move focus between the auth fields (and reveal toggles) in visual order, as it does with
  today's inputs; it never inserts a tab character. Each masked field's reveal toggle follows its field in that order.
- **FR-013**: Each covered field MUST keep its accessible name (its visible label, or "<table> key/value N" for parameter
  rows) so it can be found by label.

### Key Entities

- **Auth field**: one free-text value of the active auth type, identified by a stable field name
  (`auth.<type>.<field>`, parameter rows `auth.oauth2.<list>.<index>.<key|value>`), inspected for references.
- **Variable reference**: a `{{name}}` occurrence with its field, position, state, scope and masked display value
  (existing concept, now reported for every auth field).
- **Inspection scope**: the set of variable tables a field resolves against — a request's chain (FR-007) or a
  collection/folder's chain (FR-008).

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% of the fields listed in FR-002 show variable highlighting, completion and the card on request, alias,
  example, collection and folder Authorization tabs (verified by component tests per field group).
- **SC-002**: For every covered field, the inspection reports a reference at the correct position for a `{{var}}` placed
  in it (verified by integration scenarios).
- **SC-003**: Zero secret values appear in clear in any auth field, hover, card or completion list in the masked-field and
  secret-variable test cases.
- **SC-004**: A request with an environment variable in API key auth (header and query) sends the resolved value in 100%
  of the integration runs.
- **SC-005**: Highlights in a collection/folder Authorization tab appear after the same 120 ms debounce as a request
  URL bar, and one collection/folder inspection stays within the per-inspection budget already set for requests
  (under 100 ms).

## Assumptions

- The existing single-line variable editor of the URL bar and tables is reused for the auth fields; the look of
  highlights, hovers and cards is unchanged.
- "Move to secret variable" (selection-based) keeps its current coverage (URL, table rows, path variables); extending it
  to auth fields is out of scope.
- Inherited auth shown on a request tab stays a note; editing inherited auth happens on the owning collection/folder tab.
- Sending already resolves auth fields correctly (verified: existing scenarios for env var in Bearer token, Basic auth and
  inherited collection auth); no send-path change is planned, only new locking scenarios for API key.
- Fields whose OAuth 2.0 grant hides them are still stored, inspected and resolved as today.

## Out of Scope

- Variable support in the read-only OAuth 2.0 token panel (current token, expiry).
- "Move to secret variable" for auth fields.
- Any change to how auth values are stored, exported or imported.
