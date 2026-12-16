# Contract: `progress.live.steps[].checks`

The shape is the one of XEN-026. What is listed with `expected: true`, given
`lib = "globalThis.lib = { T: (n, f) => pm.test(n, f), a() { lib.T(\"one\", f); lib.T(\"two\", f) }, b() { pm.test(\"three\", f) } }"`:

| Script | Expected labels |
|---|---|
| `eval(pm.collectionVariables.get("lib")); lib.a()` | `one`, `two` |
| `eval(pm.collectionVariables.get("missing")); pm.test("x", f)` | `x` |
| ``pm.test(`run ${pm.response.code} ok`, f)`` | `run … ok` |
| `pm.test(pm.info.requestName, f)` | `Test #1` |
| `for (const k of ["p", "e"]) pm.test("is " + k, f)` | `is p`, `is e` |
| `function a() { pm.test("a", f) } a(); a()` | `a`, `a` |
| `const get = (p) => pm.sendRequest({ url: "https://x" + p }); get("/1")` | `GET https://x/1` |
| `const k = "p"; if (k === "e") pm.test("e", f)` | none |

Order is the order of the calls.
