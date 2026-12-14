package runstepstate

import (
	"strings"

	"github.com/brienze1/xenon/internal/domain/enums"
)

const (
	Waiting enums.RunStepState = "waiting"
	Running enums.RunStepState = "running"
	Passed  enums.RunStepState = "passed"
	Failed  enums.RunStepState = "failed"
	NotRun  enums.RunStepState = "not_run"
	Stopped enums.RunStepState = "stopped"
	Unknown enums.RunStepState = "unknown"
)

func GetRunStepState(s string) enums.RunStepState {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "waiting":
		return Waiting
	case "running":
		return Running
	case "passed":
		return Passed
	case "failed":
		return Failed
	case "not_run":
		return NotRun
	case "stopped":
		return Stopped
	default:
		return Unknown
	}
}
