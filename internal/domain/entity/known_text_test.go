package entity

import "testing"

func TestKnownTextJoin(t *testing.T) {
	unknown := NewUnknownText()
	cases := []struct {
		text  KnownText
		label string
		exact bool
		named bool
	}{
		{NewKnownText("ready"), "ready", true, true},
		{NewKnownText("a").Join(NewKnownText("b")), "ab", true, true},
		{NewKnownText("a ").Join(unknown).Join(NewKnownText(" b")), "a … b", false, true},
		{unknown.Join(unknown), "…", false, false},
		{NewKnownText("a").Join(unknown).Join(unknown).Join(NewKnownText("b")), "a…b", false, true},
		{unknown.Join(NewKnownText("!")), "…!", false, false},
		{KnownText{}.Join(NewKnownText("a")).Join(KnownText{}), "a", true, true},
	}
	for _, tc := range cases {
		if tc.text.String() != tc.label || tc.text.IsExact() != tc.exact || tc.text.IsNamed() != tc.named {
			t.Errorf("%q: exact %t, named %t, want %q %t %t", tc.text, tc.text.IsExact(), tc.text.IsNamed(), tc.label, tc.exact, tc.named)
		}
	}
}

func TestKnownTextFits(t *testing.T) {
	partly := NewKnownText("a ").Join(NewUnknownText()).Join(NewKnownText(" b ")).Join(NewUnknownText()).Join(NewKnownText("c"))
	cases := map[string]bool{"a 1 b 2c": true, "a  b c": true, "a 1 b 2": false, "x a 1 b c": false, "a c": false}
	for text, want := range cases {
		if partly.Fits(text) != want {
			t.Errorf("Fits(%q) = %t", text, !want)
		}
	}
	if exact := NewKnownText("a"); !exact.Fits("a") || exact.Fits("ab") {
		t.Error("an exact text fits only itself")
	}
	if overlapping := NewKnownText("ab").Join(NewUnknownText()).Join(NewKnownText("ba")); overlapping.Fits("aba") {
		t.Error("parts may not overlap")
	}
}
