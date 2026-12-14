package enums

import "strings"

type RunRowState string

func (v RunRowState) Equals(raw string) bool {
	return strings.EqualFold(string(v), raw)
}

func (v RunRowState) String() string {
	return string(v)
}
