# Quickstart: validating XEN-025

Prerequisites (fresh worktree): `cd frontend && npm ci && cd .. && make bindings` (Vitest needs the generated bindings).

## Automated

```bash
make bdd TAG=@xen_025          # new scenarios: auth field inspection, item inspect/suggest, API key send
make bdd                      # full suite stays green
go test ./internal/domain/... # TextFields unit tests (auth_types_test.go)
cd frontend && npx vitest run src/shared/ui/single-line-editor src/shared/ui/secret-editor src/features/auth src/features/item-settings src/app/layout
make validate                 # final gate
```

Expected: every scenario/test passes; the new BDD scenarios were red before implementation (see tasks.md).

## By eye (scratchpad Vite harness + Playwright, WebKit — see the by-eye UI harness memory)

1. Environment `dev` with `token = abc`, secret `client_secret`; request Bearer `{{token}}` → Token shows `{{token}}`
   green, hover shows `abc — Environment: dev`.
2. Bearer `{{missing}}` → red; click → "is not defined" card with add buttons.
3. Type `{{to` in Token → completion lists `token`.
4. Basic password `pa55{{token}}` → `••••{{token}}`, `{{token}}` green; "Show Password" reveals `pa55{{token}}`;
   copy while masked leaves the clipboard unchanged.
5. Collection with variable `team_token`, Bearer `{{team_token}}` → collection Authorization tab shows it green, hover
   names "Collection"; folder inside shows the same.
6. Switch active environment → highlights in both the request and collection tabs update.
