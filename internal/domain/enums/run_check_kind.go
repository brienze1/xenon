package enums

import "strings"

type RunCheckKind string

func (v RunCheckKind) Equals(raw string) bool {
	return strings.EqualFold(string(v), raw)
}

func (v RunCheckKind) String() string {
	return string(v)
}
