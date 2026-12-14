package runcheckstate

import (
	"strings"

	"github.com/brienze1/xenon/internal/domain/enums"
)

const (
	Waiting enums.RunCheckState = "waiting"
	Running enums.RunCheckState = "running"
	Passed  enums.RunCheckState = "passed"
	Failed  enums.RunCheckState = "failed"
	Skipped enums.RunCheckState = "skipped"
	Done    enums.RunCheckState = "done"
	NotRun  enums.RunCheckState = "not_run"
	Unknown enums.RunCheckState = "unknown"
)

func GetRunCheckState(s string) enums.RunCheckState {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "waiting":
		return Waiting
	case "running":
		return Running
	case "passed":
		return Passed
	case "failed":
		return Failed
	case "skipped":
		return Skipped
	case "done":
		return Done
	case "not_run":
		return NotRun
	default:
		return Unknown
	}
}
