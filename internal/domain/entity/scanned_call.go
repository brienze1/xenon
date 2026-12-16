package entity

import "github.com/brienze1/xenon/internal/domain/enums"

// ScannedCall is a pm.test or pm.sendRequest found before its script runs; Text is the test's name, or the request's
// method and URL separated by a space.
type ScannedCall struct {
	Kind enums.RunCheckKind
	Text KnownText
}
