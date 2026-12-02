# Implementation Plan: Variables in the Authorization tab

**Branch**: `xen-025` | **Date**: 2026-11-27 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/XEN-025-auth-field-variables/spec.md`

## Summary

Turn every free-text field of the Authorization tab into the single-line variable editor the URL bar uses (highlight,
`{{` completion, hover card), with a masked variant for the six secret fields. Backend: extend auth `TextFields` so the
inspection reports every field `MapText` resolves, and add `VariableService.InspectItem` / `SuggestItem` so collection
and folder tabs get the same feedback scoped to `ancestors + item`. Sending is unchanged (already resolves); two API key
scenarios lock it. Research: [research.md](research.md). Contracts: [contracts/](contracts/).

## Technical Context

**Language/Version**: Go 1.26 (go.mod; toolchain go1.27.x); TypeScript 5 + React 19 (frontend)

**Primary Dependencies**: Wails v3 bindings; CodeMirror 6 (`@codemirror/state`, `@codemirror/view`) behind
`shared/ui/single-line-editor`; Zustand stores

**Storage**: none changed (workspace YAML, vault, app-data untouched)

**Testing**: Godog BDD (`test/integration`), Go unit tests for domain `TextFields`, Vitest + Testing Library for frontend

**Target Platform**: Wails desktop app (macOS WebKit, Windows WebView2, Linux WebKitGTK)

**Project Type**: desktop app (Go core + React UI)

**Performance Goals**: one item inspection under 100 ms for 200 occurrences (BDD, SC-005); item inspection debounced at the request builder's `INSPECT_DELAY_MS` (120 ms); no additional
backend cost beyond one inspection per debounce (same as a request tab, `inspect_performance.feature` budget unchanged)

**Constraints**: secret values never in clear (constitution II); frontend import boundaries (frontend-architecture skill)

**Scale/Scope**: 6 auth types, 32 fixed fields + OAuth 2.0 parameter rows; 5 host tab kinds (request, alias, example,
collection, folder)

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- [x] **I. Local-first** — no new state on disk; two read-only bindings over existing files.
- [x] **II. Secrets** — inspection/suggestion reuse the existing masked `display_value` and value-less secret
  suggestions; masked editor hides literal secret text and blocks copy while masked; no logging of auth text beyond the
  existing `LogValue` (which omits secrets).
- [x] **III. Go owns logic** — resolution, scope chain and masking of variable values stay in Go; React only renders
  ranges. Wails is imported only in `internal/infra/server/binding`.
- [x] **IV. Architecture skills** — every file placed below per `architecture.md` and `frontend-architecture`.
- [x] **V. BDD-first** — feature files listed below; red before green; only outer boundaries faked.
- [x] **VI. Postman parity** — Postman highlights and completes variables in every auth field; nothing beyond.
- [x] **VII. Cross-platform** — no platform-specific code; masking via editor decorations works in all webviews.

Post-design re-check: unchanged, all ✅.

## Project Structure

### Documentation (this feature)

```text
specs/XEN-025-auth-field-variables/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── variable-service-item.md
│   └── auth-fields-ui.md
├── checklists/
└── tasks.md
```

### Source Code (repository root)

```text
internal/
├── domain/entity/
│   ├── oauth2_config.go         ← TextFields: append tokenName…resource + param rows
│   ├── oauth2_param.go          ← (exists) used for row key/value
│   ├── awsv4_auth.go            ← TextFields: append region, service
│   ├── digest_auth.go           ← TextFields: append realm, nonce, nonceCount, clientNonce, opaque
│   └── auth_types_test.go       ← update length/position assertions for the appended fields
├── application/
│   ├── adapter/
│   │   ├── inspect_item_variables.go   ← NEW InspectItemVariablesService interface
│   │   └── suggest_item_variables.go   ← NEW SuggestItemVariablesService interface
│   ├── usecase/
│   │   └── inspect_auth_variables.go   ← NEW InspectAuthVariables(auth, context, dynamicNames)
│   └── service/
│       ├── request_variables.go        ← NEW loadItem(ctx, localId, root, itemId) = FindAncestors + FindContainer → loadChain
│       ├── inspect_item_variables.go   ← NEW service
│       └── suggest_item_variables.go   ← NEW service (reuses usecase.SuggestVariables)
├── integration/
│   ├── adapter/variable_inspect_controller.go   ← add InspectItem, SuggestItem
│   └── entrypoint/
│       ├── dto/inspect_item_variables.go        ← NEW {local_id, item_id, auth} + ToEntity + LogValue
│       ├── dto/suggest_item_variables.go        ← NEW {local_id, item_id, prefix}
│       └── controller/variable_inspect.go       ← InspectItem (VAR-17400), SuggestItem (VAR-18400)
└── infra/
    ├── dependency/application/inspect_item_variables.go  ← NEW singleton
    ├── dependency/application/suggest_item_variables.go  ← NEW singleton
    ├── dependency/controller/variable_inspect.go           ← pass the two new services
    └── server/binding/variable.go                         ← InspectItem, SuggestItem

frontend/src/
├── shared/ui/single-line-editor/
│   ├── SingleLineEditor.tsx       ← `masked` prop: mask decorations + copy/cut guard
│   ├── masked-ranges.ts           ← NEW pure maskedRanges(text, cursor)
│   └── masked-ranges.test.ts      ← NEW
├── shared/ui/secret-editor/
│   ├── SecretEditor.tsx           ← NEW SingleLineEditor masked + reveal IconButton
│   ├── SecretEditor.module.css    ← NEW
│   └── SecretEditor.test.tsx      ← NEW
├── platform/services/variables.ts ← inspectItemVariables, suggestItemVariables
├── features/auth/
│   ├── model.ts                   ← NEW AuthFieldVariables
│   └── components/
│       ├── AuthTextField.tsx      ← NEW label + SingleLineEditor | SecretEditor wired to variables
│       ├── AuthEditor.tsx         ← `variables?` prop; Bearer/Basic via AuthTextField; pass down
│       ├── ApiKeyForm.tsx, AwsV4Form.tsx, DigestForm.tsx, OAuth2Form.tsx, OAuth2Params.tsx ← AuthTextField
│       └── *.test.tsx             ← selectors move to role textbox by label; new decoration/completion cases
├── features/item-settings/
│   ├── model.ts                   ← ItemEntry.inspection
│   └── store.ts                   ← inspect, suggest, refreshInspections; debounce on auth edits
├── features/request-builder/
│   ├── components/VariableCard.tsx   ← props: inspection, onChanged, showRequestLink (no tabId)
│   └── components/RequestBuilder.tsx ← passes its tab's inspection/inspect to VariableCard
└── app/
    ├── bootstrap.ts                    ← also refresh item inspections on env/variables/vault changes
    └── layout/
        ├── RequestAuth.tsx             ← variables from useVariableEditing(tabId)
        ├── ItemAuth.tsx                ← DecorationCardContext + variables from useItemVariableEditing
        └── use-item-variable-editing.ts ← NEW (decorationsByField + toCompletions over the item store)

test/integration/features/
├── variables/auth_field_inspection.feature   ← NEW (@xen_025): every field per type reported; only active type; param rows
├── variables/item_inspect_and_suggest.feature ← NEW (@xen_025): InspectItem/SuggestItem scope, masking, errors
└── auth/api_key.feature                       ← + 2 scenarios (@xen_025): env vars in key/value, header and query
```

**Structure Decision**: single repo, existing Clean Architecture layers (Go) and feature folders (React). No new
packages; new files sit next to their siblings.

## Requirement → test map

| Requirement | Locked by |
|-------------|-----------|
| FR-001, FR-002, FR-013 | Vitest: `features/auth/components/*.test.tsx` (each field gets decorations by its field name, accessible by label) |
| FR-003 | Vitest: auth field completion; BDD `item_inspect_and_suggest.feature` (SuggestItem) |
| FR-004 | BDD `auth_field_inspection.feature`; Go `auth_types_test.go` |
| FR-005, FR-006, FR-006a, FR-006b | Vitest: `masked-ranges.test.ts`, `SecretEditor.test.tsx`, `SingleLineEditor.test.tsx` (copy/cut/dragstart prevented, no secret in text content) |
| FR-007 | Vitest `app/layout/RequestAuth.test.tsx` (decorations from the tab inspection) |
| FR-008 | BDD `item_inspect_and_suggest.feature` |
| FR-009 | Vitest item-settings store (debounced inspect on auth edit, refreshInspections); `app/bootstrap.test.ts` |
| FR-010 | BDD item scenarios assert masked `display_value` / no secret value and "the log output should not contain" the literal password; Vitest masked rendering |
| FR-013a | Vitest Tab order in `AuthEditor.test.tsx` (Username → Password → Show Password) |
| FR-011 | BDD `auth/api_key.feature` new scenarios |
| FR-012 | Existing auth/item save tests stay green (no storage change) |

## Complexity Tracking

No constitution violations.
