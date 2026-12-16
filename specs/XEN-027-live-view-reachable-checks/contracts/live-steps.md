# Contract: `progress.live.steps[].checks`

The shape is the one in `specs/XEN-026-runner-live-view/contracts/runner-live.md`. Only which calls are
listed with `expected: true` changes:

| Script | Expected checks |
|---|---|
| `const lib = function () { pm.test("a", f) }; pm.variables.set("lib", lib.toString())` | none |
| `function check() { pm.test("a", f) } check()` | `a` |
| `function inner() { pm.test("a", f) } function outer() { inner() }` | none |
| the same, then `outer()` | `a` |
| `const check = () => pm.test("a", f); [1].forEach(check)` | `a` |
| `const lib = { check() { pm.test("a", f) } }; lib.check()` | `a` |
| `(() => { pm.test("a", f) })()` | `a` |
| `var r = pm.sendRequest("https://x/a")` | `GET https://x/a`, once |

A check that runs unlisted is appended with `expected: false`.
