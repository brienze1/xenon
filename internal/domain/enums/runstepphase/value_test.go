package runstepphase

import (
	"strings"
	"testing"
)

func TestGetRunStepPhase(t *testing.T) {
	cases := []struct {
		raw  string
		want any
	}{
		{raw: "pre_request", want: PreRequest},
		{raw: "request", want: Request},
		{raw: "post_response", want: PostResponse},
	}
	for _, tc := range cases {
		for _, raw := range []string{tc.raw, strings.ToUpper(tc.raw), " " + tc.raw + " "} {
			if got := GetRunStepPhase(raw); got != tc.want {
				t.Errorf("GetRunStepPhase(%q) = %q, want %q", raw, got, tc.want)
			}
		}
	}
	if got := GetRunStepPhase("not-a-value"); got != Unknown {
		t.Errorf("GetRunStepPhase(unknown) = %q, want unknown", got)
	}
}
