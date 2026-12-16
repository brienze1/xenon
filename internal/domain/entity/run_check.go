package entity

import (
	"strconv"

	"github.com/brienze1/xenon/internal/domain/enums"
	"github.com/brienze1/xenon/internal/domain/enums/runcheckkind"
	"github.com/brienze1/xenon/internal/domain/enums/runcheckstate"
)

var numberedLabels = map[enums.RunCheckKind]string{runcheckkind.Test: "Test #", runcheckkind.SendRequest: "pm.sendRequest #"}

// RunCheck is one pm.test or pm.sendRequest of a running script step; Expected is false for a call the scan missed.
type RunCheck struct {
	Kind     enums.RunCheckKind
	State    enums.RunCheckState
	Label    string
	Error    string
	Text     KnownText
	Expected bool
	inFlight bool
}

// NewRunChecks lists a script's scanned calls as waiting checks, labelled by what is known of them, else "Test #n" or
// "pm.sendRequest #n", n counting the calls of that kind from 1.
func NewRunChecks(scan ScriptScan) []RunCheck {
	checks := make([]RunCheck, 0, len(scan.Calls))
	counts := map[enums.RunCheckKind]int{}
	for _, call := range scan.Calls {
		counts[call.Kind]++
		check := RunCheck{Kind: call.Kind, State: runcheckstate.Waiting, Label: call.Text.String(), Text: call.Text, Expected: true}
		if !call.Text.IsNamed() && !call.Text.IsExact() {
			check.Label = numberedLabels[call.Kind] + strconv.Itoa(counts[call.Kind])
		}
		checks = append(checks, check)
	}
	return checks
}

func (c RunCheck) hasExactly(text string) bool {
	return c.Text.IsExact() && c.Text.String() == text
}

func (c RunCheck) fits(text string) bool {
	return c.Text.IsNamed() && c.Text.Fits(text)
}

func (c RunCheck) isUnnamed() bool {
	return !c.Text.IsNamed() && !c.Text.IsExact()
}

func (c RunCheck) isUnmatched() bool {
	return c.Expected && (c.State == runcheckstate.Waiting || c.State == runcheckstate.Running && !c.inFlight)
}

func (c RunCheck) isOpen() bool {
	return c.State == runcheckstate.Waiting || c.State == runcheckstate.Running
}

func (c RunCheck) isResolved() bool {
	return !c.isOpen() && c.State != runcheckstate.NotRun
}

func (c RunCheck) withTest(test TestResult) RunCheck {
	c.Label = test.Name
	switch {
	case test.IsSkipped():
		c.State = runcheckstate.Skipped
	case test.IsFailed():
		c.State = runcheckstate.Failed
		c.Error = test.ErrorMessage
	default:
		c.State = runcheckstate.Passed
	}
	return c
}
