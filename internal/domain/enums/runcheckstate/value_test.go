package runcheckstate

import (
	"strings"
	"testing"
)

func TestGetRunCheckState(t *testing.T) {
	cases := []struct {
		raw  string
		want any
	}{
		{raw: "waiting", want: Waiting},
		{raw: "running", want: Running},
		{raw: "passed", want: Passed},
		{raw: "failed", want: Failed},
		{raw: "skipped", want: Skipped},
		{raw: "done", want: Done},
		{raw: "not_run", want: NotRun},
	}
	for _, tc := range cases {
		for _, raw := range []string{tc.raw, strings.ToUpper(tc.raw), " " + tc.raw + " "} {
			if got := GetRunCheckState(raw); got != tc.want {
				t.Errorf("GetRunCheckState(%q) = %q, want %q", raw, got, tc.want)
			}
		}
	}
	if got := GetRunCheckState("not-a-value"); got != Unknown {
		t.Errorf("GetRunCheckState(unknown) = %q, want unknown", got)
	}
}
