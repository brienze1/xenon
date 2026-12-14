package enums

import "strings"

type RunStepPhase string

func (v RunStepPhase) Equals(raw string) bool {
	return strings.EqualFold(string(v), raw)
}

func (v RunStepPhase) String() string {
	return string(v)
}
