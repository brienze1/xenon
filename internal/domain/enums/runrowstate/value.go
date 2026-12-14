package runrowstate

import (
	"strings"

	"github.com/brienze1/xenon/internal/domain/enums"
)

const (
	Pending  enums.RunRowState = "pending"
	Running  enums.RunRowState = "running"
	NotRun   enums.RunRowState = "not_run"
	Executed enums.RunRowState = "executed"
	Unknown  enums.RunRowState = "unknown"
)

func GetRunRowState(s string) enums.RunRowState {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "pending":
		return Pending
	case "running":
		return Running
	case "not_run":
		return NotRun
	case "executed":
		return Executed
	default:
		return Unknown
	}
}
