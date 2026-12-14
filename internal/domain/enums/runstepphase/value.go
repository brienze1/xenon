package runstepphase

import (
	"strings"

	"github.com/brienze1/xenon/internal/domain/enums"
)

const (
	PreRequest   enums.RunStepPhase = "pre_request"
	Request      enums.RunStepPhase = "request"
	PostResponse enums.RunStepPhase = "post_response"
	Unknown      enums.RunStepPhase = "unknown"
)

func GetRunStepPhase(s string) enums.RunStepPhase {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "pre_request":
		return PreRequest
	case "request":
		return Request
	case "post_response":
		return PostResponse
	default:
		return Unknown
	}
}
