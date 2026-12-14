package runrowstate

import (
	"strings"
	"testing"
)

func TestGetRunRowState(t *testing.T) {
	cases := []struct {
		raw  string
		want any
	}{
		{raw: "pending", want: Pending},
		{raw: "running", want: Running},
		{raw: "not_run", want: NotRun},
		{raw: "executed", want: Executed},
	}
	for _, tc := range cases {
		for _, raw := range []string{tc.raw, strings.ToUpper(tc.raw), " " + tc.raw + " "} {
			if got := GetRunRowState(raw); got != tc.want {
				t.Errorf("GetRunRowState(%q) = %q, want %q", raw, got, tc.want)
			}
		}
	}
	if got := GetRunRowState("not-a-value"); got != Unknown {
		t.Errorf("GetRunRowState(unknown) = %q, want unknown", got)
	}
}
