package enums

import "strings"

type RunCheckState string

func (v RunCheckState) Equals(raw string) bool {
	return strings.EqualFold(string(v), raw)
}

func (v RunCheckState) String() string {
	return string(v)
}
