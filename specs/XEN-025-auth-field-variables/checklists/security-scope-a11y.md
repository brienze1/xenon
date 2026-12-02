# Release-Gate Checklist: Variables in the Authorization tab — secrets, scope, accessibility

**Purpose**: Unit tests for the requirements of XEN-025 in three risk areas: secret handling in masked fields and
variable display, variable-scope correctness (request vs collection/folder tabs), and accessibility of the auth editors.
**Created**: 2026-11-27
**Feature**: [spec.md](../spec.md)
**Audience / depth**: implementer + PR reviewer; release gate.

**Note**: Every item was evaluated against the artifacts. Items that failed on the first pass were fixed in
spec/plan/tasks/contracts in the same run; the fix is named on the item.

## Secret handling — completeness

- [x] CHK001 Is the exact set of masked fields enumerated, with no "etc."? [Completeness, Spec §FR-005, US2 scenario 6] — six fields listed identically in FR-005, US2 and contracts/auth-fields-ui.md.
- [x] CHK002 Is the masking rule defined for every character class — complete references, the open reference at the cursor, other unclosed `{{`, literals? [Clarity, Spec §FR-005, §FR-006a] — FR-006a pins the open-reference rule to the completion grammar; contract gives worked examples.
- [x] CHK003 Are requirements stated for secret text leaking through assistive technology (accessible text of masked characters)? [Gap, resolved, Spec §FR-005] — fixed: FR-005 now requires masked characters to be absent from rendered and accessible text; T021 asserts it.
- [x] CHK004 Are clipboard exfiltration paths covered beyond copy/cut (drag-out of a selection)? [Gap, resolved, Spec §FR-006b] — fixed: FR-006b adds drag-out; T021/T025 cover `dragstart`.
- [x] CHK005 Is the reveal behaviour's lifetime specified (initial state, persistence, re-masking)? [Clarity, Spec §FR-006, Edge Cases] — starts masked on every mount, never stored; re-masks on tab or auth-type switch.
- [x] CHK006 Are secret-variable values specified as masked in hovers, cards and completion, not only in the field? [Completeness, Spec §FR-010, US2 scenario 3–4] — FR-010 names all four surfaces; reuses the existing secret rules.
- [x] CHK007 Are logging requirements stated for the new backend calls so secret auth text never reaches logs? [Gap, resolved, Spec §FR-010, Constitution II] — fixed: FR-010 limits logs to ids and the redacted `entity.Auth` log form (which records only `has…` flags for tokens, passwords, secrets and API key values — verified in `internal/domain/entity/auth*.go`); BDD scenario T028(10) asserts the log.
- [x] CHK008 Is the boundary between "secret variable" (value masked by the backend) and "masked field" (literal text hidden by the UI) unambiguous? [Clarity, Spec US2, §FR-005, §FR-010] — FR-005/006 govern field literals; FR-010 governs variable values; terms are not mixed.

## Secret handling — consistency & coverage

- [x] CHK009 Is the masked-field behaviour consistent with constitution II ("masking is the default; revealing is an explicit user action")? [Consistency, Constitution II, Spec §FR-006] — reveal only via the labelled toggle; default masked.
- [x] CHK010 Are requirements defined for locked-vault and missing-secret states inside auth fields? [Coverage, Edge Cases] — existing "locked secret"/"missing secret" states and tooltips apply unchanged.
- [x] CHK011 Is it explicit that no storage, export or import of auth values changes? [Completeness, Spec §FR-012, Out of Scope] — FR-012 and Out of Scope state it; T050 locks it with the pre-existing save tests.

## Variable scope correctness

- [x] CHK012 Is the request/alias/example scope defined by reference to an existing, verified behaviour rather than restated loosely? [Clarity, Spec §FR-007] — "same scopes as the URL bar of that tab"; research R3 traces it to `requestVariables.loadIn`.
- [x] CHK013 Is the collection/folder scope defined precisely, including that folders hold no variables? [Clarity, Spec §FR-008] — FR-008 states it; verified in `Collection.OwnVariables()` and `BuildVariableContext` (root collection only).
- [x] CHK014 Is the exclusion of other collections' variables specified with an acceptance scenario? [Coverage, Spec US3 scenario 3] — folder referencing another collection's variable is unresolved and not suggested.
- [x] CHK015 Are unsaved-request and no-ancestor scopes defined? [Edge Case, Spec Edge Cases] — unsaved request: environment + globals only.
- [x] CHK016 Is it specified which variable values highlights reflect when the collection's Variables tab has unsaved edits? [Gap, resolved, Spec Edge Cases] — fixed: "Unsaved variable edits" edge case — saved tables, same as request tabs.
- [x] CHK017 Are stale or cross-workspace inspection answers addressed? [Gap, resolved, Spec Edge Cases] — fixed: "Workspace switch" edge case; T042 implements the guard, T030 tests it.
- [x] CHK018 Are refresh triggers enumerated (field edit, card edit, environment change) and consistent between request and item tabs? [Consistency, Spec §FR-009] — same three triggers; plan maps them to T030/T033/T042/T043/T046.
- [x] CHK019 Is "only the active auth type is inspected" stated so stale hidden-type references never colour or warn? [Clarity, Spec §FR-004, Edge Cases] — FR-004 and the "Auth type switched" edge case; T005(e).
- [x] CHK020 Are the inspected field names defined unambiguously, including parameter-row indexing? [Clarity, data-model.md, contracts/auth-fields-ui.md] — 0-based list index, all rows enabled or not.
- [x] CHK021 Are error outcomes of the new item calls specified (validation, unknown item, request id, unknown workspace)? [Completeness, contracts/variable-service-item.md] — VAR-17400/18400, TRE-30404, TRE-03404, WKS-07404 (codes verified in source).

## Accessibility & UI of auth editors

- [x] CHK022 Does every covered field have a defined accessible name, including parameter rows? [Completeness, Spec §FR-013, contract table] — visible label; rows `<list label> key|value N` (matches today's aria-labels).
- [x] CHK023 Is keyboard focus order specified now that inputs become rich editors (Tab must not insert characters)? [Gap, resolved, Spec §FR-013a] — fixed: FR-013a added; T023 tests Username → Password → Show Password.
- [x] CHK024 Is the reveal toggle's accessible name and state defined? [Clarity, Spec §FR-006, contract] — `Show <label>` / `Hide <label>`, `aria-pressed`.
- [x] CHK025 Is single-line behaviour (pasted line breaks) specified? [Edge Case, Spec Edge Cases] — pasted line breaks become spaces, as in the URL bar.
- [x] CHK026 Are the highlight states and their meaning reused from existing fields rather than redefined (so colour is not the only carrier — tooltips carry the state text)? [Consistency, Spec §FR-001] — same four states and the same hover text as URL/Params/Headers/Body.
- [x] CHK027 Is the coverage of host tabs complete (request, alias, example, collection, folder)? [Coverage, Spec US1 scenario 5, US3] — all five named; plan maps hosts to `RequestAuth` / `ItemAuth`.

## Measurability & traceability

- [x] CHK028 Is the collection/folder responsiveness criterion quantified? [Ambiguity, resolved, Spec §SC-005] — fixed: SC-005 now states the 120 ms debounce and a < 100 ms per-inspection budget; T028(11) measures it.
- [x] CHK029 Can SC-003 ("zero secret values in clear") be verified objectively? [Measurability, Spec §SC-003] — BDD "response should not contain" + Vitest text-content assertions (T021, T028).
- [x] CHK030 Does every FR map to at least one task and test? [Traceability, plan.md Requirement → test map] — map covers FR-001…FR-013a; speckit-analyze reported 100% coverage.
- [x] CHK031 Is the claim "sending already resolves auth" backed by verified evidence rather than assumed? [Assumption, research R1] — verified: `resolve_request_variables.go` (`request.MapText`) runs before `send_run.go` `authorize`; existing scenarios cited; API key locked by T047.
