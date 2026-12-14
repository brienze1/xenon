package entity

import (
	"strconv"

	"github.com/brienze1/xenon/internal/domain/enums"
	"github.com/brienze1/xenon/internal/domain/enums/runcheckkind"
	"github.com/brienze1/xenon/internal/domain/enums/runcheckstate"
)

// RunCheck is one pm.test or pm.sendRequest of a running script step; Expected is false for a call the scan missed.
type RunCheck struct {
	Kind        enums.RunCheckKind
	State       enums.RunCheckState
	Label       string
	LiteralName string
	Method      string
	URL         string
	Error       string
	Expected    bool
	inFlight    bool
}

// NewRunChecks lists a script's scanned calls as waiting checks: literal tests by name, else "Test #n"; literal
// requests by method and URL, else "pm.sendRequest #n", n counting the calls of that kind from 1.
func NewRunChecks(scan ScriptScan) []RunCheck {
	checks := make([]RunCheck, 0, len(scan.Calls))
	counts := map[enums.RunCheckKind]int{}
	for _, call := range scan.Calls {
		counts[call.Kind]++
		check := RunCheck{Kind: call.Kind, State: runcheckstate.Waiting, Expected: true}
		switch {
		case call.Kind == runcheckkind.Test && call.Literal:
			check.Label, check.LiteralName = call.Name, call.Name
		case call.Kind == runcheckkind.Test:
			check.Label = "Test #" + strconv.Itoa(counts[call.Kind])
		case call.Literal:
			check.Method, check.URL = call.Method, call.URL
			check.Label = call.Method + " " + call.URL
		default:
			check.Label = "pm.sendRequest #" + strconv.Itoa(counts[call.Kind])
		}
		checks = append(checks, check)
	}
	return checks
}

func (c RunCheck) isTest() bool {
	return c.Kind == runcheckkind.Test
}

func (c RunCheck) isLiteral() bool {
	return c.LiteralName != "" || c.URL != ""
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
	if c.LiteralName == "" {
		c.Label = test.Name
	}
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
