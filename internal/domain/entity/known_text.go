package entity

import (
	"slices"
	"strings"
	"unicode"
)

const unknownPart = "…"

// KnownText is text known before a script runs; something is unknown between two consecutive parts.
type KnownText struct {
	parts []string
}

func NewKnownText(text string) KnownText {
	return KnownText{parts: []string{text}}
}

func NewUnknownText() KnownText {
	return KnownText{parts: []string{"", ""}}
}

func (k KnownText) IsExact() bool {
	return len(k.parts) == 1
}

// IsNamed reports whether a known part has a letter or a digit, so the text says something about itself.
func (k KnownText) IsNamed() bool {
	return slices.ContainsFunc(k.parts, func(part string) bool {
		return strings.ContainsFunc(part, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) })
	})
}

// Join is the concatenation of both texts; unknown parts that meet become one.
func (k KnownText) Join(other KnownText) KnownText {
	if len(k.parts) == 0 {
		return other
	}
	if len(other.parts) == 0 {
		return k
	}
	last := len(k.parts) - 1
	seam := k.parts[last] + other.parts[0]
	parts := slices.Clone(k.parts[:last])
	if seam != "" || last == 0 || len(other.parts) == 1 {
		parts = append(parts, seam)
	}
	return KnownText{parts: append(parts, other.parts[1:]...)}
}

func (k KnownText) Parts() []string {
	return slices.Clone(k.parts)
}

func (k KnownText) Size() int {
	size := 0
	for _, part := range k.parts {
		size += len(part)
	}
	return size
}

// MapParts changes every known part.
func (k KnownText) MapParts(change func(string) string) KnownText {
	parts := make([]string, 0, len(k.parts))
	for _, part := range k.parts {
		parts = append(parts, change(part))
	}
	return KnownText{parts: parts}
}

// Fits reports whether the text can be this one: it has the known parts in order, the first at its start and the
// last at its end.
func (k KnownText) Fits(text string) bool {
	if len(k.parts) < 2 {
		return k.String() == text
	}
	rest, starts := strings.CutPrefix(text, k.parts[0])
	if !starts {
		return false
	}
	last := len(k.parts) - 1
	for _, part := range k.parts[1:last] {
		_, after, found := strings.Cut(rest, part)
		if !found {
			return false
		}
		rest = after
	}
	return strings.HasSuffix(rest, k.parts[last])
}

func (k KnownText) String() string {
	return strings.Join(k.parts, unknownPart)
}
