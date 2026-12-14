package runcheckkind

import (
	"strings"
	"testing"
)

func TestGetRunCheckKind(t *testing.T) {
	cases := []struct {
		raw  string
		want any
	}{
		{raw: "test", want: Test},
		{raw: "send_request", want: SendRequest},
	}
	for _, tc := range cases {
		for _, raw := range []string{tc.raw, strings.ToUpper(tc.raw), " " + tc.raw + " "} {
			if got := GetRunCheckKind(raw); got != tc.want {
				t.Errorf("GetRunCheckKind(%q) = %q, want %q", raw, got, tc.want)
			}
		}
	}
	if got := GetRunCheckKind("not-a-value"); got != Unknown {
		t.Errorf("GetRunCheckKind(unknown) = %q, want unknown", got)
	}
}
