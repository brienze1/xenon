package sandbox

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/brienze1/xenon/internal/domain/entity"
)

func libraryScope() entity.ScriptContext {
	return entity.ScriptContext{
		IterationData: map[string]any{"row": "r1", "api": "https://row"},
		Scopes: entity.ScriptScopes{
			Collection: entity.NewScriptScope("Live", []entity.ScriptVariable{
				entity.NewScriptVariable("lib", `globalThis.lib = { T: (n, f) => pm.test(n, f), a() { lib.T("one", f); lib.T("two", f) }, b() { pm.test("three", f) } }`),
				entity.NewScriptVariable("expression", `(function () { pm.test("value", f) })`),
				entity.NewScriptVariable("nested", `eval(pm.collectionVariables.get("lib")); lib.b(); eval(pm.collectionVariables.get("nested"))`),
				entity.NewScriptVariable("broken", `pm.test("x", `),
				entity.NewScriptVariable("api", "https://collection"),
				{Key: "off", Value: `pm.test("off", f)`, Disabled: true},
			}),
			Globals: entity.NewScriptScope("Globals", []entity.ScriptVariable{entity.NewScriptVariable("host", "https://h")}),
		},
	}
}

func scanned(text string) string {
	scan := NewScriptRunnerWebservice().Scan(context.Background(), entity.ScriptRef{Text: text}, libraryScope())
	parts := make([]string, 0, len(scan.Calls))
	for _, call := range scan.Calls {
		parts = append(parts, fmt.Sprintf("%s|%s", call.Kind, call.Text))
	}
	return strings.Join(parts, ";")
}

func TestScan(t *testing.T) {
	cases := []struct {
		source string
		want   string
	}{
		{`pm.test("ok", fn)`, "test|ok"},
		{`pm.test(name, fn)`, "test|…"},
		{"pm.test(`a`, fn)", "test|a"},
		{"pm.test(`a ${x}`, fn)", "test|a …"},
		{`pm.test.skip("later", fn)`, "test|later"},
		{`pm.sendRequest("https://x/a", cb)`, "send_request|GET https://x/a"},
		{`pm.sendRequest({url: "https://x/b", method: "POST"}, cb)`, "send_request|POST https://x/b"},
		{`pm.sendRequest({url: {raw: "https://x/c"}}, cb)`, "send_request|GET https://x/c"},
		{`pm.sendRequest(req, cb)`, "send_request|…"},
		{`pm.sendRequest({url: u}, cb)`, "send_request|…"},
		{"// pm.test(\"c\", fn)\nconst s = \"pm.test('d')\"", ""},
		{`for (let i = 0; i < 3; i++) { pm.test("e", fn) }`, "test|e"},
		{`if (x) { pm.test("f", fn) }`, "test|f"},
		{`pm.sendRequest("u", () => { pm.test("inner", fn) }); pm.test("after", fn)`, "send_request|GET u;test|inner;test|after"},
		{`const lib = function () { pm.test("a", f) }; pm.variables.set("lib", lib.toString())`, ""},
		{`const lib = () => { pm.test("a", f) }; String(lib); "" + lib`, ""},
		{`function check() { pm.test("a", f) } check()`, "test|a"},
		{`check(); function check() { pm.test("a", f) }`, "test|a"},
		{`function inner() { pm.test("a", f) } function outer() { inner() }`, ""},
		{`function inner() { pm.test("a", f) } function outer() { inner() } outer()`, "test|a"},
		{`function a() { pm.test("a", f); b() } function b() { pm.test("b", f); a() } a()`, "test|a;test|b"},
		{`const check = () => pm.test("a", f); [1].forEach(check)`, "test|a"},
		{`let check; check = function () { pm.test("a", f) }; check.call(null)`, "test|a"},
		{`const lib = {}; lib.a = () => pm.test("a", f); lib.b = () => pm.test("b", f); lib.a?.()`, "test|a"},
		{`const lib = { a() { pm.test("a", f) }, b: () => pm.test("b", f), [c]: () => pm.test("c", f) }; run(lib.b.bind(lib))`, "test|c;test|b"},
		{`const lib = { get() { pm.test("a", f) } }; pm.variables.get("x"); console.log("x")`, ""},
		{`const lib = { get() { pm.test("a", f) } }; pm.variables.get("x"); lib.get()`, "test|a"},
		{`const x = { run() { pm.test("a", f) } }; const y = { run() { pm.test("b", f) } }; x.run()`, "test|a"},
		{`const x = { run() { pm.test("a", f) } }; const y = { run() { pm.test("b", f) } }; find().run()`, "test|a;test|b"},
		{`class T { constructor() { pm.test("new", f) } a() { pm.test("a", f) } b = () => pm.test("b", f); c() { pm.test("c", f) } } const t = new T(); t.a(); t.b()`, "test|new;test|a;test|b"},
		{`function T() { pm.test("a", f) } new T()`, "test|a"},
		{`(() => { pm.test("a", f) })(); (function () { pm.test("b", f) }())`, "test|a;test|b"},
		{`new Promise(() => pm.test("a", f)); setTimeout(function tick() { pm.test("b", f) })`, "test|a;test|b"},
		{`const make = () => () => pm.test("a", f); make()()`, "test|a"},
		{`pm.test("outer", check); function check() { pm.test("a", f) }`, "test|outer;test|a"},
		{`var r = pm.sendRequest("https://x/a")`, "send_request|GET https://x/a"},
		{`(() => { var r = pm.sendRequest("https://x/a") })()`, "send_request|GET https://x/a"},
		{`pm.test(`, ""},
		{``, ""},
		{`eval(pm.collectionVariables.get("lib")); lib.a()`, "test|one;test|two"},
		{`const cv = pm.collectionVariables; eval(cv.get("lib")); lib.b()`, "test|three"},
		{`eval(pm.variables.get("expression"))()`, "test|value"},
		{`const run = eval("(" + pm.variables.get("expression") + ")"); run()`, "test|value"},
		{`eval(pm.variables.get("nested"))`, "test|three"},
		{`eval(pm.variables.get("missing")); eval(pm.variables.get("off")); eval(pm.variables.get("broken")); pm.test("x", f)`, "test|x"},
		{`pm.globals.set("new", "pm.test('set', f)"); eval(pm.globals.get("new"))`, "test|set"},
		{`if (x) { pm.collectionVariables.set("api", "y") } pm.test(pm.collectionVariables.get("api"), f)`, "test|…"},
		{`pm.collectionVariables.unset("api"); pm.test("a" + pm.collectionVariables.get("api"), f)`, "test|a…"},
		{`pm.globals.set(key, 1); pm.test("a" + pm.globals.get("host"), f)`, "test|a…"},
		{"pm.test(`run ${pm.response.code} ok`, f)", "test|run … ok"},
		{`pm.test(pm.info.requestName, f)`, "test|…"},
		{`for (const k of ["p", "e"]) pm.test("is " + k, f)`, "test|is p;test|is e"},
		{`for (const { k, n = 2 } of [{ k: "p" }]) pm.test(k + n, f)`, "test|p2"},
		{`["p", "e"].forEach((k) => pm.test("is " + k.toUpperCase(), f))`, "test|is P;test|is E"},
		{`for (const k of list) pm.test("is " + k, f)`, "test|is …"},
		{`for (const k of ["a", "b", "c"]) { if (k === "a") continue; pm.test(k, f); break }`, "test|b"},
		{`function a() { pm.test("a", f) } a(); a()`, "test|a;test|a"},
		{`const get = (p) => pm.sendRequest({ url: "https://x" + p }); get("/1")`, "send_request|GET https://x/1"},
		{"const api = async (m, p) => { const req = { url: check(url(p)), method: m }; return pm.sendRequest(req) }; const url = (s) => pm.variables.replaceIn(s); function check(u) { if (!/x/.test(u)) throw new Error(u); return u } await api('post', `{{host}}/v1/${id}/x`)", "send_request|POST https://h/v1/…/x"},
		{`pm.sendRequest("{{api}}/a/{{none}}")`, "send_request|GET https://row/a/…"},
		{`const k = "p"; if (k === "e") pm.test("e", f)`, ""},
		{`const k = "p"; if (k !== "p" || !k) { pm.test("e", f) } else pm.test("p", f)`, "test|p"},
		{`const go = () => { if (x) return; pm.test("a", f); return; pm.test("dead", f) }; go()`, "test|a"},
		{`let n = "a"; if (x) n = "b"; pm.test("n " + n, f)`, "test|n …"},
		{`let n = 0; n++; pm.test("n " + n, f); pm.test("m " + (1 + 2), f)`, "test|n …;test|m …"},
		{`let n = "a"; n += "b"; pm.test(n, f)`, "test|ab"},
		{`const o = { ...{ a: "x" } }; o.b = "y"; pm.test(o.a + o["b"], f)`, "test|xy"},
		{`const name = (k) => { if (k) return "yes"; return "no" }; pm.test(name(1), f); pm.test(name(x), f)`, "test|yes;test|…"},
		{`const pick = x ? "a" : "b"; pm.test("p " + pick, f); x && pm.test("and", f); null ?? pm.test("null", f)`, "test|p …;test|and;test|null"},
		{`try { pm.test("try", f); throw x } catch (e) { pm.test("catch " + e, f) } finally { pm.test("finally", f) } pm.test("after", f)`, "test|try;test|catch …;test|finally;test|after"},
		{`switch (x) { case 1: pm.test("1", f); break; default: pm.test("d", f) }`, "test|1;test|d"},
		{`while (x) { pm.test("w", f) } do { pm.test("d", f) } while (x); for (const k in o) pm.test("in " + k, f)`, "test|w;test|d;test|in …"},
		{`class A { go() { this.hi("a") } hi(n) { pm.test(n, f) } } class B extends A { constructor() { super(); this.go() } } new B()`, "test|a"},
		{`class A { static go() { pm.test("s", f) } #p() { pm.test("p", f) } run() { this.#p() } } A.go(); new A().run()`, "test|s;test|p"},
		{`const wait = (fn) => { setTimeout(() => fn(), 1) }; wait(() => pm.test("a", f)); const drop = (fn) => 1; drop(() => pm.test("b", f))`, "test|a;test|b"},
		{`const o = { data() { pm.test("a", f) } }; show(x.data)`, ""},
		{`const [a, { b }] = ["x", { b: "y" }]; pm.test(a + b, f)`, "test|xy"},
		{`const go = (...a) => pm.test("rest", f); go(...list); go.apply(null, ["x"])`, "test|rest;test|rest"},
	}
	for _, tc := range cases {
		if got := scanned(tc.source); got != tc.want {
			t.Errorf("Scan(%q) = %q, want %q", tc.source, got, tc.want)
		}
	}
}

func TestScanLimits(t *testing.T) {
	cases := map[string]int{
		`const go = () => { for (const a of L) for (const b of L) pm.test("a", f) }; const L = [` + strings.Repeat("1,", 40) + `]; go()`: maxScannedCalls,
		`for (const a of [` + strings.Repeat("1,", maxFollowedItems+1) + `]) pm.test("a", f)`:                                            1,
		`const a = () => { b(); b() }; const b = () => { c(); c() }; ` + doubling("c", 30) + ` pm.test("first", f); a()`:                 1,
	}
	for source, want := range cases {
		if got := strings.Count(scanned(source), "test|"); got != want {
			t.Errorf("%.60s…: %d calls, want %d", source, got, want)
		}
	}
}

func doubling(name string, levels int) string {
	source := ""
	for level := range levels {
		next := fmt.Sprintf("%s%d", name, level)
		source += fmt.Sprintf("const %s = () => { %s(); %s() };", name, next, next)
		name = next
	}
	return source
}

func TestScanIsFastOnALargeLibrary(t *testing.T) {
	library := strings.Builder{}
	library.WriteString("globalThis.s = {};")
	for index := range 1000 {
		fmt.Fprintf(&library, "s.step%d = async (k) => { const r = await pm.sendRequest({ url: `https://x/${k}/%d` }); pm.test(`step %d ${k}`, f) };\n", index, index, index)
	}
	scope := entity.ScriptContext{Scopes: entity.ScriptScopes{Globals: entity.NewScriptScope("g", []entity.ScriptVariable{entity.NewScriptVariable("lib", library.String())})}}
	started := time.Now()
	scan := NewScriptRunnerWebservice().Scan(context.Background(), entity.ScriptRef{Text: `eval(pm.globals.get("lib")); s.step7("a"); s.step8("b")`}, scope)
	if elapsed := time.Since(started); elapsed > time.Second || len(scan.Calls) != 4 || library.Len() < 100_000 {
		t.Errorf("%d calls of %d bytes in %s", len(scan.Calls), library.Len(), elapsed)
	}
}

func TestScanStopsGrowingValues(t *testing.T) {
	fifty := "[" + strings.Repeat("1,", maxFollowedItems) + "]"
	cases := map[string]string{
		`let s = "ab"; for (const i of ` + fifty + `) s += s; pm.test("end", f)`:                     "test|end",
		`let s = ["ab"]; for (const i of ` + fifty + `) s = [...s, ...s]; pm.test("end", f)`:         "test|end",
		`var x = "x += ' '; eval(x)"; eval(x); pm.test("end", f)`:                                    "test|end",
		`const o = {}; o.o = o; const l = [o]; for (const i of l) l.push(i); pm.test("end", f); o()`: "test|end",
	}
	for source, want := range cases {
		if got := scanned(source); got != want {
			t.Errorf("%.70s…: %.80s, want %s", source, got, want)
		}
	}
}
