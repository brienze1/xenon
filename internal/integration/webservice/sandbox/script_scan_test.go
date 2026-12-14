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
		{`pm.test(`, ""},
		{``, ""},
	}
	for _, tc := range cases {
		if got := scanned(tc.source); got != tc.want {
			t.Errorf("Scan(%q) = %q, want %q", tc.source, got, tc.want)
		}
	}
}
