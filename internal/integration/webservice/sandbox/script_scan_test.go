package sandbox

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/brienze1/xenon/internal/domain/entity"
)

func scanned(text string) string {
	scan := NewScriptRunnerWebservice().Scan(context.Background(), entity.ScriptRef{Text: text})
	parts := make([]string, 0, len(scan.Calls))
	for _, call := range scan.Calls {
		parts = append(parts, fmt.Sprintf("%s|%s|%s %s|%t", call.Kind, call.Name, call.Method, call.URL, call.Literal))
	}
	return strings.Join(parts, ";")
}

func TestScan(t *testing.T) {
	cases := []struct {
		source string
		want   string
	}{
		{`pm.test("ok", fn)`, "test|ok| |true"},
		{`pm.test(name, fn)`, "test|| |false"},
		{"pm.test(`a`, fn)", "test|a| |true"},
		{"pm.test(`a ${x}`, fn)", "test|| |false"},
		{`pm.test.skip("later", fn)`, "test|later| |true"},
		{`pm.sendRequest("https://x/a", cb)`, "send_request||GET https://x/a|true"},
		{`pm.sendRequest({url: "https://x/b", method: "POST"}, cb)`, "send_request||POST https://x/b|true"},
		{`pm.sendRequest({url: {raw: "https://x/c"}}, cb)`, "send_request||GET https://x/c|true"},
		{`pm.sendRequest(req, cb)`, "send_request|| |false"},
		{`pm.sendRequest({url: u}, cb)`, "send_request|| |false"},
		{"// pm.test(\"c\", fn)\nconst s = \"pm.test('d')\"", ""},
		{`for (let i = 0; i < 3; i++) { pm.test("e", fn) }`, "test|e| |true"},
		{`if (x) { pm.test("f", fn) }`, "test|f| |true"},
		{`pm.sendRequest("u", () => { pm.test("inner", fn) }); pm.test("after", fn)`, "send_request||GET u|true;test|inner| |true;test|after| |true"},
		{`const lib = function () { pm.test("a", f) }; pm.variables.set("lib", lib.toString())`, ""},
		{`const lib = () => { pm.test("a", f) }; eval("(" + lib + ")()"); eval(String(lib))`, ""},
		{`function check() { pm.test("a", f) } check()`, "test|a| |true"},
		{`check(); function check() { pm.test("a", f) }`, "test|a| |true"},
		{`function inner() { pm.test("a", f) } function outer() { inner() }`, ""},
		{`function inner() { pm.test("a", f) } function outer() { inner() } outer()`, "test|a| |true"},
		{`function a() { pm.test("a", f); b() } function b() { pm.test("b", f); a() } a()`, "test|a| |true;test|b| |true"},
		{`const check = () => pm.test("a", f); [1].forEach(check)`, "test|a| |true"},
		{`let check; check = function () { pm.test("a", f) }; check.call(null)`, "test|a| |true"},
		{`const lib = {}; lib.a = () => pm.test("a", f); lib.b = () => pm.test("b", f); lib.a?.()`, "test|a| |true"},
		{`const lib = { a() { pm.test("a", f) }, b: () => pm.test("b", f), ["c"]: () => pm.test("c", f) }; run(lib.b.bind(lib))`, "test|b| |true;test|c| |true"},
		{`const lib = { get() { pm.test("a", f) } }; pm.variables.get("x"); console.log("x")`, ""},
		{`const lib = { get() { pm.test("a", f) } }; pm.variables.get("x"); lib.get()`, "test|a| |true"},
		{`const x = { run() { pm.test("a", f) } }; const y = { run() { pm.test("b", f) } }; x.run()`, "test|a| |true;test|b| |true"},
		{`class T { constructor() { pm.test("new", f) } a() { pm.test("a", f) } b = () => pm.test("b", f); c() { pm.test("c", f) } } const t = new T(); t.a(); t.b()`, "test|new| |true;test|a| |true;test|b| |true"},
		{`function T() { pm.test("a", f) } new T()`, "test|a| |true"},
		{`(() => { pm.test("a", f) })(); (function () { pm.test("b", f) }())`, "test|a| |true;test|b| |true"},
		{`new Promise(() => pm.test("a", f)); setTimeout(function tick() { pm.test("b", f) })`, "test|a| |true;test|b| |true"},
		{`const make = () => () => pm.test("a", f); make()()`, "test|a| |true"},
		{`pm.test("outer", check); function check() { pm.test("a", f) }`, "test|outer| |true;test|a| |true"},
		{`var r = pm.sendRequest("https://x/a")`, "send_request||GET https://x/a|true"},
		{`(() => { var r = pm.sendRequest("https://x/a") })()`, "send_request||GET https://x/a|true"},
		{`pm.test(`, ""},
		{``, ""},
	}
	for _, tc := range cases {
		if got := scanned(tc.source); got != tc.want {
			t.Errorf("Scan(%q) = %q, want %q", tc.source, got, tc.want)
		}
	}
}
