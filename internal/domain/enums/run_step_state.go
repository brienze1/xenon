package enums

import "strings"

type RunStepState string

func (v RunStepState) Equals(raw string) bool {
	return strings.EqualFold(string(v), raw)
}

func (v RunStepState) String() string {
	return string(v)
}
