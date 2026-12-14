# Quickstart: validating the Runner live view (XEN-026)

## Prerequisites

Fresh worktree setup (see the `fresh-worktree-setup` memory): `make setup` after toolchain bumps,
`cd frontend && npm ci`, then `make bindings` before Vitest.

## Automated checks

```bash
make bdd TAG=@xen_026                # new Godog scenarios (run_live_rows / run_live_steps / run_live_storage)
make bdd                             # full suite, every pre-existing runner feature included
go test ./internal/domain/... ./internal/integration/webservice/sandbox/...   # ListRunRows, RunRowLive, script scan
cd frontend && npm run test -- runner  # results.ts, RunResults, RunLiveSteps, follow hook, store
make validate                        # final gate
```

Expected: all green. The new scenarios were red before implementation (proved by `/create-tests`).

## By-eye run (screenshot for the PR)

1. In a workspace, make a folder `Live` with three requests against a slow local target (for
   example `https://httpbin.org/delay/2`, or any endpoint that answers after about 2 s):
   - `A` with a collection pre-request script `console.log("pre")`;
   - `B` with a post-response script:
     ```js
     pm.test("status is 200", () => pm.response.to.have.status(200));
     ["one", "two", "three"].forEach((step) => {
       pm.sendRequest("https://httpbin.org/delay/1", () => pm.test("call " + step, () => {}));
     });
     if (false) { pm.test("never", () => {}); }
     ```
   - `C` plain.
2. Run the folder with 2 iterations.
3. Check:
   - all 6 rows are listed at once under "Iteration 1" and "Iteration 2"; one is Running (cyan,
     pulsing, ticking time), the rest Pending (outline dot, dimmed); chips read All 6, Pending 6;
   - expand `B` while it runs: steps "Collection pre-request · …", "Request", "Post-response ·
     B"; checks `status is 200`, `GET https://httpbin.org/delay/1` ×1 listed + 2 appended,
     `Test #2` (the `"call " + step` test, appended twice more), `never`; they resolve one by
     one; `never` ends Not run (struck through);
   - the console lines appear while the row runs;
   - press Stop during iteration 2: the running row is Cancelled and shows the step it stopped at;
     the rest are Not run; Pending chip empties;
   - reopen the run from Runs (and after restarting Xenon): the same Not run rows; Export JSON has
     no `planned`/`steps`/`position` keys.
4. Take a screenshot of step 3's expanded live row for the PR.
