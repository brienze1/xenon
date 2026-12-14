package runcheckkind

import (
	"strings"

	"github.com/brienze1/xenon/internal/domain/enums"
)

const (
	Test        enums.RunCheckKind = "test"
	SendRequest enums.RunCheckKind = "send_request"
	Unknown     enums.RunCheckKind = "unknown"
)

func GetRunCheckKind(s string) enums.RunCheckKind {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "test":
		return Test
	case "send_request":
		return SendRequest
	default:
		return Unknown
	}
}
