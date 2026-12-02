---

description: "Task list for XEN-025 — variables in the Authorization tab"
---

# Tasks: Variables in the Authorization tab

**Input**: Design documents from `specs/XEN-025-auth-field-variables/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/, quickstart.md

**Tests**: MANDATORY (constitution V, BDD-first). Each story starts with its Godog feature / Vitest cases, proven red
before implementation. All new Godog scenarios carry the `@xen_025` tag (plus `@all`).

**Organization**: grouped by user story (US1 P1, US2 P1, US3 P2, US4 P2 from spec.md).

## Format: `[ID] [P?] [Story] Description`

- **[P]**: can run in parallel (different files, no dependency on an incomplete task)
- **[Story]**: US1–US4 from spec.md

## Path Conventions

Go backend under `internal/`, React under `frontend/src/`, BDD under `test/integration/`. Backend files follow
`.claude/skills/architecture.md` and its per-concern skills; frontend files follow
`.claude/skills/frontend-architecture/SKILL.md`.

---

## Phase 1: Setup

- [ ] T001 Prepare the worktree for Vitest and BDD: `cd frontend && npm ci && cd .. && make bindings` (per the fresh-worktree notes); run `make bdd TAG=@variables` and `cd frontend && npx vitest run src/features/auth` once to record the green baseline

---

## Phase 2: Foundational (blocks US1, US2 and US3)

**Purpose**: the auth feature's variable contract and the field component every story renders.

- [ ] T002 Add `AuthFieldVariables` (`decorationsOf(field: string): readonly EditorDecoration[] | undefined`, `completionSource: CompletionSource`) in `frontend/src/features/auth/model.ts`, importing the types from `@/shared/ui/code-editor/editor-extensions`
- [ ] T003 Create `frontend/src/features/auth/components/AuthTextField.tsx`: props `label`, `field` (inspection field name), `value`, `placeholder?`, `variables?: AuthFieldVariables`, `onChange`; renders the visible label and a `SingleLineEditor` (`label` = visible label, `decorations={variables?.decorationsOf(field)}`, `completionSource={variables?.completionSource}`); reuse `AuthForm.module.css` `.field` for the label and pass `className={styles.editor}` to the editor — a new `.editor` rule in `AuthForm.module.css` with the same box as today's `.input` (30px min-height, border, radius, surface background, mono font, small size) and the cyan outline on `:focus-within` instead of `:focus-visible`
- [ ] T004 Add `variables?: AuthFieldVariables` to `AuthEditor` in `frontend/src/features/auth/components/AuthEditor.tsx` and pass it to `ApiKeyForm`, `OAuth2Form` (→ `OAuth2Params`), `AwsV4Form`, `DigestForm` (prop plumbing only; fields change in US1)

**Checkpoint**: `npx vitest run src/features/auth` still green (no rendering change yet).

---

## Phase 3: User Story 1 — See and pick variables in a request's auth fields (Priority: P1) 🎯 MVP

**Goal**: every plain auth field highlights, completes and opens the card on request/alias/example tabs; the inspection
reports every auth field.

**Independent Test**: Bearer `{{token}}` with `token` in the active environment is highlighted resolved, hover shows the
value and scope, `{{to` offers `token` (spec US1).

### Tests for User Story 1 (write first, prove red) ⚠️

- [ ] T005 [P] [US1] Write `test/integration/features/variables/auth_field_inspection.feature` (`@all @xen_025 @variables @inspect @auth`), reusing the existing steps ("I call \"VariableService.Inspect\" with", "the response should contain the field … equal to …", "… array length equal to …") and the environment/variable Background pattern of `inspect_and_suggest.feature`: (a) Scenario Outline over OAuth 2.0 fields `tokenName`, `redirectUri`, `state`, `codeVerifier`, `headerPrefix`, `audience`, `resource` — a `{{user}}` in that field is reported with `field` = `auth.oauth2.<name>`, `status` = `resolved`; (b) OAuth 2.0 parameter rows: `{{user}}` in `token_request_params[1].value` and `{{user}}` in `auth_request_params[0].key` are reported as `auth.oauth2.tokenRequestParams.1.value` and `auth.oauth2.authRequestParams.0.key`, `refresh_request_params[0].value` as `auth.oauth2.refreshRequestParams.0.value`, a disabled row is still reported; (c) Scenario Outline AWS `region`, `service` → `auth.awsv4.<name>`; (d) Scenario Outline Digest `realm`, `nonce`, `nonce_count`, `client_nonce`, `opaque` → `auth.digest.realm|nonce|nonceCount|clientNonce|opaque`; (e) a reference in a non-active type's fields (`bearer.token` while type is `digest`) is not reported; (f) offsets: `x{{user}}` in `auth.awsv4.region` has `start` 1, `end` 9. Use the dto JSON names from `internal/integration/entrypoint/dto/auth*.go` for the request payloads
- [ ] T006 [US1] Run `make bdd TAG=@xen_025` and record that every T005 scenario is red (fields missing from `references`; (e) is red too because it uses the Digest realm, a field not inspected yet)
- [ ] T007 [P] [US1] Update `internal/domain/entity/auth_types_test.go`: `OAuth2Config.TextFields` returns the 8 existing fields at the same positions followed by `tokenName, redirectUri, state, codeVerifier, headerPrefix, audience, resource`, then each `authRequestParams`, `tokenRequestParams`, `refreshRequestParams` row's `key`, `value` (names per data-model.md); `AwsV4Auth.TextFields` length 5 ending `region, service`; `DigestAuth.TextFields` length 7 ending `realm, nonce, nonceCount, clientNonce, opaque`; prove red with `go test ./internal/domain/entity/...`
- [ ] T008 [P] [US1] Vitest in `frontend/src/features/auth/components/AuthEditor.test.tsx`: with a fake `variables` whose `decorationsOf` returns a `danger` decoration titled `missing` for `auth.bearer.token`, the Token editor (role textbox, name `Token`) shows the `{{missing}}` mark; Basic username, API key key/value likewise for `auth.basic.username`, `auth.apikey.key`, `auth.apikey.value`; typing `{{to` in Token calls `completionSource` and offers its option; migrate the existing selectors from `input[name=…]` to `getByRole('textbox', { name })`; prove red
- [ ] T009 [P] [US1] Vitest in `frontend/src/features/auth/components/OAuth2Form.test.tsx` and new `frontend/src/features/auth/components/AwsV4Form.test.tsx`, `DigestForm.test.tsx`: each plain field of contracts/auth-fields-ui.md is a textbox named by its label and shows the decoration returned for its field name (including OAuth 2.0 parameter rows named `Token request key 1` / `Token request value 1` → `auth.oauth2.tokenRequestParams.0.key|value`); prove red
- [ ] T010 [P] [US1] Vitest in `frontend/src/app/layout/RequestAuth.test.tsx`: with a tab whose `inspection` has a reference on `auth.bearer.token`, the Token field shows it (decorations come from `useVariableEditing(tabId)`); prove red

### Implementation for User Story 1

- [ ] T011 [US1] Append the new fields to `OAuth2Config.TextFields` in `internal/domain/entity/oauth2_config.go` (params via a `paramFields(prefix, list string, params []OAuth2Param)` helper beside `mapParams`, all rows in order, `key` then `value`), `AwsV4Auth.TextFields` in `internal/domain/entity/awsv4_auth.go`, `DigestAuth.TextFields` in `internal/domain/entity/digest_auth.go`; follow `entities.md`, `comments.md`; T007 and T005 go green
- [ ] T012 [US1] Replace the Bearer token and Basic username `<input>`s in `frontend/src/features/auth/components/AuthEditor.tsx` with `AuthTextField` (`auth.bearer.token`, `auth.basic.username`); Basic password stays as is until US2
- [ ] T013 [P] [US1] Replace the inputs of `frontend/src/features/auth/components/ApiKeyForm.tsx` (`auth.apikey.key`, `auth.apikey.value`) with `AuthTextField`, keeping placeholders
- [ ] T014 [P] [US1] Replace the plain inputs of `frontend/src/features/auth/components/OAuth2Form.tsx` (token name, callback URL, auth URL, access token URL, client ID, username, code verifier, scope, state, header prefix, refresh token URL, audience, resource) with `AuthTextField` using the field names of contracts/auth-fields-ui.md; remove the local `TextField` component's non-secret branch
- [ ] T015 [P] [US1] Replace the key/value inputs of `frontend/src/features/auth/components/OAuth2Params.tsx` with `SingleLineEditor`s labelled `<label> key N` / `<label> value N`, field `auth.oauth2.<list>.<N-1>.key|value`; add a `list` prop (`authRequestParams` | `tokenRequestParams` | `refreshRequestParams`) passed from `OAuth2Form`
- [ ] T016 [P] [US1] Replace access key, region and service inputs in `frontend/src/features/auth/components/AwsV4Form.tsx` with `AuthTextField`
- [ ] T017 [P] [US1] Replace username, realm, nonce, nonce count, client nonce, opaque inputs in `frontend/src/features/auth/components/DigestForm.tsx` with `AuthTextField`
- [ ] T018 [US1] Compose in `frontend/src/app/layout/RequestAuth.tsx`: `const { decorationsOf, completionSource } = useVariableEditing(tabId)` and pass `variables={{ decorationsOf, completionSource }}` (memoized) to `AuthEditor`; no `selectIn` ("Move to secret variable" stays out of scope)
- [ ] T019 [US1] Run T005–T010: all green; `make bdd TAG=@variables` and `npx vitest run src/features/auth src/app/layout` green

**Checkpoint**: request, alias and example Authorization tabs highlight, complete and open the card on every plain field.

---

## Phase 4: User Story 2 — Secret auth fields stay masked while showing variables (Priority: P1)

**Goal**: the six secret fields use a masked variable editor with a reveal toggle and blocked copy/cut while masked.

**Independent Test**: `pa55{{suffix}}` in Basic password renders `••••{{suffix}}`, reveal shows it, copy while masked
does nothing (spec US2).

### Tests for User Story 2 (write first, prove red) ⚠️

- [ ] T020 [P] [US2] Vitest `frontend/src/shared/ui/single-line-editor/masked-ranges.test.ts`: every example of contracts/auth-fields-ui.md "Masked editor" (complete references, open reference at cursor, open reference not at cursor, adjacent references, empty text, text with only literals, `{{a{b` with cursor at the end (a brace after `{{` → masked), UTF-16 units such as an emoji counting 2); prove red (module missing)
- [ ] T021 [P] [US2] Vitest `frontend/src/shared/ui/single-line-editor/SingleLineEditor.test.tsx`: with `masked`, `pa55{{x}}` shows `••••` and `{{x}}` (the document text reported by `onChange` stays real); decorations on `{{x}}` still render; a `copy`, a `cut` and a `dragstart` event are `defaultPrevented` and the text is unchanged; the editor's `textContent` (and so its accessible text) contains `••••` and never `pa55`; without `masked` none is prevented; prove red
- [ ] T022 [P] [US2] Vitest `frontend/src/shared/ui/secret-editor/SecretEditor.test.tsx`: starts masked; button `Show Password` (`aria-pressed=false`) reveals `pa55{{x}}` and becomes `Hide Password` (`aria-pressed=true`); a remount starts masked again; completion source is called while masked; prove red
- [ ] T023 [P] [US2] Vitest in `frontend/src/features/auth/components/AuthEditor.test.tsx`, `OAuth2Form.test.tsx`, `AwsV4Form.test.tsx`, `DigestForm.test.tsx`: Basic password, OAuth 2.0 client secret and password, AWS secret key and session token, Digest password each render masked with a `Show <label>` toggle and show the decoration for their field name; in Basic auth, Tab from Username focuses Password, then `Show Password` (FR-013a); prove red

### Implementation for User Story 2

- [ ] T024 [US2] Implement `maskedRanges(text: string, cursor: number): { from: number; to: number }[]` in `frontend/src/shared/ui/single-line-editor/masked-ranges.ts` (complete references use the backend grammar of `internal/domain/entity/reference.go`, `\{\{([^{}]*?)\}\}`; the open reference is the one `variableCompletionQuery` finds — the last `{{` before the cursor with no `{`/`}` between it and the cursor — and is unmasked only when it is not part of a complete reference); T020 green
- [ ] T025 [US2] Add `masked?: boolean` to `frontend/src/shared/ui/single-line-editor/SingleLineEditor.tsx`: a state field recomputing `Decoration.replace` widgets (one `•` per masked UTF-16 unit) from `maskedRanges(doc, selection.main.head)` on doc/selection change, toggled with a `Compartment` when `masked` changes; `EditorView.domEventHandlers({ copy, cut, dragstart })` that `preventDefault()` while masked; T021 green
- [ ] T026 [US2] Create `frontend/src/shared/ui/secret-editor/SecretEditor.tsx` (+ `SecretEditor.module.css`): `SingleLineEditor` props + local `revealed` state (initial `false`), an `IconButton` labelled `Show <label>` / `Hide <label>` with `aria-pressed`; T022 green
- [ ] T027 [US2] Add `secret?: boolean` to `AuthTextField` (`frontend/src/features/auth/components/AuthTextField.tsx`) rendering `SecretEditor`; switch Basic password (`AuthEditor.tsx`), OAuth 2.0 client secret and password (`OAuth2Form.tsx`, removing the local `TextField`), AWS secret key and session token (`AwsV4Form.tsx`), Digest password (`DigestForm.tsx`) to `AuthTextField secret`; T023 green

**Checkpoint**: no native password input remains in `features/auth`; every secret field is masked with variable support.

---

## Phase 5: User Story 3 — Variables in collection and folder auth (Priority: P2)

**Goal**: collection/folder Authorization tabs highlight, complete and open the card, scoped to the item and its
ancestors.

**Independent Test**: collection variable `team_token` + collection Bearer `{{team_token}}` → resolved with scope
Collection; `{{te` offers `team_token` (spec US3).

### Tests for User Story 3 (write first, prove red) ⚠️

- [ ] T028 [P] [US3] Write `test/integration/features/variables/item_inspect_and_suggest.feature` (`@all @xen_025 @variables @inspect @suggest`), Background: workspace `Acme` with environment `dev` (`token=abc`, secret `env_secret`), active; collection `billing` with variables `team_token=t-1`, secret `col_secret`; folder `invoices` inside `billing`; collection `other` with variable `other_only=x`; globals `region=eu`. Scenarios: (1) `VariableService.InspectItem` for `billing` with Bearer `{{team_token}}` → `references.0.field` `auth.bearer.token`, `status` `resolved`, `scope` `collection`, `display_value` `t-1`; (2) same for `invoices` resolves `team_token` from `billing`; (3) `invoices` with Bearer `{{other_only}}` → `unresolved`; (4) Basic `{{token}}`/`{{region}}` → scopes `environment` and `globals`; (5) Bearer `{{col_secret}}` → `secret` true and the response does not contain the secret's value; (6) OAuth 2.0 `{{team_token}}` in `token_request_params[0].value` → field `auth.oauth2.tokenRequestParams.0.value`; (7) `scopes` lists the environment, `billing` collection and globals tables; (8) `VariableService.SuggestItem` for `invoices` prefix `te` → `team_token` first; prefix `other` → empty; secret suggestions carry no value; (9) errors: blank `item_id` → `VAR-17400`, blank `local_id` on SuggestItem → `VAR-18400`, unknown id → `TRE-30404`, a request's id → `TRE-03404`, unregistered `local_id` → `WKS-07404`; (10) InspectItem and SuggestItem with Basic password `pa55-literal` / prefix `te` → "the log output should not contain \"pa55-literal\"" (FR-010); (11) mirroring `inspect_performance.feature`: InspectItem for `billing` with the 200-occurrence payload in Bearer token, called twice → "the last call should have taken less than 100 ms" and the response does not contain the secret's value (SC-005). Reuse existing steps only
- [ ] T029 [US3] Run `make bdd TAG=@xen_025` and record T028 red (`VariableService.InspectItem` / `SuggestItem` do not exist)
- [ ] T030 [P] [US3] Vitest `frontend/src/features/item-settings/store.test.ts`: `inspect(itemId)` stores the inspection from a mocked `inspectItemVariables`; an `edit` with `auth` schedules one inspect after `INSPECT_DELAY_MS`, an edit without `auth` does not; a stale answer (auth draft changed meanwhile, or workspace switched) is dropped; `refreshInspections()` inspects every loaded item; `suggest` returns the mocked suggestions; prove red
- [ ] T031 [P] [US3] Vitest `frontend/src/app/layout/ItemAuth.test.tsx` (new): with an item entry whose `inspection` has a resolved reference on `auth.bearer.token`, the Token field shows it; hovering opens `VariableCard` for the name (value textbox `Value of team_token`), without the "Variables in request →" link; prove red
- [ ] T032 [P] [US3] Vitest in the existing `frontend/src/features/request-builder/components/VariableCard.test.tsx`: migrate its `<VariableCard tabId={TAB} …>` renders to the new props (`inspection`, `onChanged`, `showRequestLink`); the card renders from the `inspection` prop and calls `onChanged` after a saved edit and after adding a variable; the "Variables in request →" link is shown only with `showRequestLink` (`RequestBuilder.test.tsx` does not render `VariableCard` directly and needs no change); prove red
- [ ] T033 [P] [US3] Vitest in `frontend/src/app/bootstrap.test.ts`: active-environment change, `onVariablesChanged` for the active workspace and `onVaultStatusChanged` also call the item-settings store's `refreshInspections`; prove red

### Implementation for User Story 3 — backend (innermost first)

- [ ] T034 [US3] Add `InspectAuthVariables(auth entity.Auth, context entity.VariableContext, dynamicNames []string) entity.VariableInspection` in `internal/application/usecase/inspect_auth_variables.go` (same loop as `InspectRequestVariables` over `auth.TextFields("auth")`), with a unit test in `internal/application/usecase/inspect_variables_test.go`; per `usecases.md`
- [ ] T035 [US3] Add `loadItem(ctx, localId, root, itemId string) (*requestScopes, error)` to `internal/application/service/request_variables.go`: `FindAncestors` + `FindContainer`, chain `append(ancestors, *container)`, then `loadChain`
- [ ] T036 [P] [US3] Add `InspectItemVariablesService` (`Inspect(ctx, localId, itemId string, auth entity.Auth) (*entity.VariableInspection, error)`) in `internal/application/adapter/inspect_item_variables.go` and `SuggestItemVariablesService` (`Suggest(ctx, localId, itemId, prefix string) ([]entity.VariableSuggestion, error)`) in `internal/application/adapter/suggest_item_variables.go`; per `services.md`
- [ ] T037 [US3] Implement `internal/application/service/inspect_item_variables.go` and `internal/application/service/suggest_item_variables.go` (constructors mirror `NewInspectVariablesService` / `NewSuggestVariablesService`; workspace via `FindWorkspace`, scopes via `loadItem`, then `InspectAuthVariables` / `usecase.SuggestVariables`; Started/Finished logs carry `localId`, `itemId` and the `entity.Auth` value — whose `LogValue` is redacted — never raw secret field text)
- [ ] T038 [P] [US3] Add DTOs `internal/integration/entrypoint/dto/inspect_item_variables.go` (`LocalId` `json:"local_id" validate:"required,not_blank"`, `ItemId` `json:"item_id" validate:"required,not_blank"`, `Auth Auth` `json:"auth"`, `ToEntity() entity.Auth`, `LogValue` = `{local_id, item_id, auth: ToEntity().LogValue()}` — the entity's redacted form: no secret field text (tokens, passwords, secrets, API key values)) and `internal/integration/entrypoint/dto/suggest_item_variables.go` (`LocalId`, `ItemId` required/not_blank, `Prefix`); per `dtos.md`
- [ ] T039 [US3] Add `InspectItem` (validation code `VAR-17400`) and `SuggestItem` (`VAR-18400`) to `internal/integration/adapter/variable_inspect_controller.go` and `internal/integration/entrypoint/controller/variable_inspect.go`, same panic/error pattern as `Inspect`; constructor takes the two new services; per `controllers.md`
- [ ] T040 [US3] Wire DI: new singletons `internal/infra/dependency/application/inspect_item_variables.go` and `suggest_item_variables.go` (same persistence getters as `inspect_variables.go`), pass them in `internal/infra/dependency/controller/variable_inspect.go`; add `InspectItem` / `SuggestItem` to `internal/infra/server/binding/variable.go`; run `make bindings` and `make sort-imports`; T028 green

### Implementation for User Story 3 — frontend

- [ ] T041 [US3] Add `inspectItemVariables(localId, itemId, auth)` and `suggestItemVariables(localId, itemId, prefix)` to `frontend/src/platform/services/variables.ts` (`toAuthDto`, `toVariableInspection`, `toVariableSuggestion`)
- [ ] T042 [US3] Add `inspection: VariableInspection | null` to `ItemEntry` in `frontend/src/features/item-settings/model.ts`; in `frontend/src/features/item-settings/store.ts` add `inspect(itemId)`, `suggest(itemId, prefix)`, `refreshInspections()`, initial `inspection: null`, inspect after `open`/`load` succeeds and debounce (`INSPECT_DELAY_MS` from `@/features/request-builder/store`) on `edit` patches containing `auth`; clear timers on `drop`/`reset`; T030 green
- [ ] T043 [US3] Decouple `frontend/src/features/request-builder/components/VariableCard.tsx` from `tabId`: props `{ name, close, inspection: VariableInspection | null, onChanged: () => Promise<void>, showRequestLink: boolean }`; update `frontend/src/features/request-builder/components/RequestBuilder.tsx` to pass its tab's inspection, `() => inspect(tabId)` and `showRequestLink`; T032 green
- [ ] T044 [US3] Create `frontend/src/app/layout/use-item-variable-editing.ts` (`useItemVariableEditing(itemId): AuthFieldVariables`, using `decorationsByField` and `variableCompletionQuery`/`toCompletions` from `@/features/request-builder/lib/*` over the item store's `inspection` and `suggest`, active environment name from the environments store)
- [ ] T045 [US3] Update `frontend/src/app/layout/ItemAuth.tsx`: pass `variables={useItemVariableEditing(slot.itemId)}` and wrap `AuthEditor` in `DecorationCardContext` rendering `VariableCard` with the item's inspection, `onChanged = () => inspect(itemId)`, `showRequestLink={false}`; T031 green
- [ ] T046 [US3] In `frontend/src/app/bootstrap.ts` call `useItemSettingsStore.getState().refreshInspections()` next to each `useRequestBuilderStore.getState().refreshInspections()` (variables changed for the active workspace, vault status changed, active environment changed); T033 green

**Checkpoint**: collection and folder Authorization tabs give the same variable feedback as request tabs.

---

## Phase 6: User Story 4 — What you see is what is sent (Priority: P2)

**Goal**: lock API key resolution on send.

**Independent Test**: env vars in API key key/value reach the target as header and as query (spec US4).

- [ ] T047 [US4] Add two scenarios tagged `@xen_025` to `test/integration/features/auth/api_key.feature`: environment `dev` active with `api_key_name=X-Api-Key`, `api_key=k3y`; API key `{{api_key_name}}` / `{{api_key}}` in `header` → the 1 "GET" request to "/things" has header `X-Api-Key` = `k3y`; in `query` → query `X-Api-Key` = `k3y`. Reuse the feature's Background and the environment steps used by `variables/resolution_fields.feature`. These are regression locks for behaviour already on `main` — resolution (`internal/application/usecase/resolve_request_variables.go`, `request.MapText`) runs before `ApplyApiKey` (`internal/application/service/send_run.go` `authorize`) — so they are expected green on first run; verify they pass

---

## Phase 7: Polish & Cross-Cutting Concerns

- [ ] T048 In `frontend/src/features/auth/components/AuthForm.module.css` drop `.input` from the `.input, .select` and `.input:focus-visible, .select:focus-visible` selectors (after US1/US2 every text input in `features/auth` is an editor styled by `.editor`, and `grep styles.input frontend/src/features/auth` returns nothing); `npx vitest run` and `npm run lint` in `frontend/` green
- [ ] T049 By-eye check per quickstart.md "By eye" steps 1–6 in the scratchpad Vite harness with Playwright WebKit; save before/after screenshots under `specs/XEN-025-auth-field-variables/screenshots/`
- [ ] T050 Run `make bdd` (full suite), `go test ./...`, `cd frontend && npx vitest run`, then `make validate`; all green — the unchanged pre-existing auth and item-settings save tests lock FR-012 (no storage change)
- [ ] T051 Run `/refactor-diff` until it reports clean

---

## Dependencies & Execution Order

- Phase 1 → Phase 2 → US1 (Phase 3) → US2 (Phase 4) (US2 changes `AuthTextField` and the same form files as US1).
- US3 backend (T028–T029, T034–T040) depends only on Phase 1 and can run in parallel with US1/US2; US3 frontend
  (T041–T046) depends on Phase 2 and T018's pattern, and on T040 for the generated bindings.
- US4 (T047) depends only on Phase 1.
- Polish after all stories.

## Parallel Opportunities

- T005, T007, T008, T009, T010 (different files) in parallel; T013–T017 in parallel after T012.
- T020–T023 in parallel.
- T028, T030–T033 in parallel; T036 and T038 in parallel.
- US3 backend in parallel with US1/US2 frontend; T047 any time.

### Parallel example

```text
Agent A: T011 (domain TextFields)          Agent B: T013–T017 (auth forms)
Agent C: T034–T040 (item inspect backend)  Agent D: T047 (API key locks)
```

## Implementation Strategy

1. MVP = Phase 1–3 (US1): the reported Bearer-token case works on request tabs.
2. US2 makes the secret fields consistent without exposing secrets.
3. US3 extends to collection/folder tabs; US4 locks the send path.
4. Polish: by-eye, full suite, `make validate`, `/refactor-diff`.
