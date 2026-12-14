package entity

import "github.com/brienze1/xenon/internal/domain/enums"

type ScannedCall struct {
	Kind    enums.RunCheckKind
	Name    string
	Method  string
	URL     string
	Literal bool
}
