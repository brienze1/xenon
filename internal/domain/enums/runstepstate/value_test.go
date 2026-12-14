package runstepstate

import (
	"strings"
	"testing"
)

func TestGetRunStepState(t *testing.T) {
	cases := []struct {
		raw  string
		want any
	}{
		{raw: "waiting", want: Waiting},
		{raw: "running", want: Running},
		{raw: "passed", want: Passed},
		{raw: "failed", want: Failed},
		{raw: "not_run", want: NotRun},
		{raw: "stopped", want: Stopped},
	}
	for _, tc := range cases {
		for _, raw := range []string{tc.raw, strings.ToUpper(tc.raw), " " + tc.raw + " "} {
			if got := GetRunStepState(raw); got != tc.want {
				t.Errorf("GetRunStepState(%q) = %q, want %q", raw, got, tc.want)
			}
		}
	}
	if got := GetRunStepState("not-a-value"); got != Unknown {
		t.Errorf("GetRunStepState(unknown) = %q, want unknown", got)
	}
}
