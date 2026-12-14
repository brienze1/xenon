package entity

import (
	"github.com/brienze1/xenon/internal/domain/enums/runcheckkind"
	"github.com/brienze1/xenon/internal/domain/enums/runcheckstate"
	"github.com/brienze1/xenon/internal/domain/enums/runstepstate"
)

const LiveConsoleLimit = 500

// RunRowLive is the live state of the running row: its steps with their checks and its most recent console lines.
type RunRowLive struct {
	Steps          []RunRowStep
	Console        []ConsoleEntry
	EarlierConsole int
}

func NewRunRowLive() *RunRowLive {
	return &RunRowLive{Steps: []RunRowStep{}, Console: []ConsoleEntry{}}
}

func (l *RunRowLive) Plan(steps []RunRowStep) {
	l.Steps = steps
}

func (l *RunRowLive) StartStep(step int) {
	if !l.has(step) {
		return
	}
	l.Steps[step].State = runstepstate.Running
	l.follow(step)
}

// FinishStep ends a step, applies the script's tests that were not recorded live, and marks its expected calls
// that never ran as not run.
func (l *RunRowLive) FinishStep(step int, failed bool, tests []TestResult) {
	if !l.has(step) {
		return
	}
	for _, test := range tests[min(l.Steps[step].recorded, len(tests)):] {
		l.RecordTest(step, test)
	}
	checks := l.Steps[step].Checks
	for index := range checks {
		if checks[index].isOpen() {
			checks[index].State = runcheckstate.NotRun
			checks[index].inFlight = false
		}
	}
	l.Steps[step].State = runstepstate.Passed
	if failed {
		l.Steps[step].State = runstepstate.Failed
	}
}

// SkipRest marks every step from the given one on as not run, with their checks.
func (l *RunRowLive) SkipRest(from int) {
	for step := max(from, 0); step < len(l.Steps); step++ {
		l.Steps[step].State = runstepstate.NotRun
		for index := range l.Steps[step].Checks {
			l.Steps[step].Checks[index].State = runcheckstate.NotRun
			l.Steps[step].Checks[index].inFlight = false
		}
	}
}

// RecordTest resolves the expected test with the same literal name, else the first non-literal one, else appends it.
func (l *RunRowLive) RecordTest(step int, test TestResult) {
	if !l.has(step) {
		return
	}
	l.Steps[step].recorded++
	at := l.match(step, func(check RunCheck) bool { return check.isTest() && check.LiteralName == test.Name })
	if at < 0 {
		at = l.match(step, func(check RunCheck) bool { return check.isTest() && check.LiteralName == "" })
	}
	if at < 0 {
		at = l.append(step, RunCheck{Kind: runcheckkind.Test})
	}
	l.Steps[step].Checks[at] = l.Steps[step].Checks[at].withTest(test)
	l.follow(step)
}

// StartRequest marks the expected pm.sendRequest with the same literal method and URL, else the first non-literal
// one, else an appended one, as running; it returns that check for FinishRequest.
func (l *RunRowLive) StartRequest(step int, method, url string) int {
	if !l.has(step) {
		return -1
	}
	isRequest := func(check RunCheck) bool { return check.Kind == runcheckkind.SendRequest }
	at := l.match(step, func(check RunCheck) bool { return isRequest(check) && check.Method == method && check.URL == url })
	if at < 0 {
		at = l.match(step, func(check RunCheck) bool { return isRequest(check) && check.URL == "" })
	}
	if at < 0 {
		at = l.append(step, RunCheck{Kind: runcheckkind.SendRequest, Label: method + " " + url})
	}
	l.Steps[step].Checks[at].State = runcheckstate.Running
	l.Steps[step].Checks[at].inFlight = true
	l.follow(step)
	return at
}

func (l *RunRowLive) FinishRequest(step, check int, failed bool) {
	if !l.has(step) || check < 0 || check >= len(l.Steps[step].Checks) {
		return
	}
	l.Steps[step].Checks[check].State = runcheckstate.Done
	l.Steps[step].Checks[check].inFlight = false
	if failed {
		l.Steps[step].Checks[check].State = runcheckstate.Failed
	}
	l.follow(step)
}

// Log appends console lines, keeping the most recent ones and counting the dropped ones.
func (l *RunRowLive) Log(entries ...ConsoleEntry) {
	l.Console = append(l.Console, entries...)
	if dropped := len(l.Console) - LiveConsoleLimit; dropped > 0 {
		l.EarlierConsole += dropped
		l.Console = append([]ConsoleEntry{}, l.Console[dropped:]...)
	}
}

// StoppedSteps are the steps as they stood when the run stopped, without checks: the running one stopped, the
// waiting ones not run.
func (l *RunRowLive) StoppedSteps() []RunRowStep {
	steps := make([]RunRowStep, 0, len(l.Steps))
	for _, step := range l.Steps {
		switch step.State {
		case runstepstate.Running:
			step.State = runstepstate.Stopped
		case runstepstate.Waiting:
			step.State = runstepstate.NotRun
		}
		step.Checks = []RunCheck{}
		step.recorded = 0
		steps = append(steps, step)
	}
	return steps
}

func (l *RunRowLive) Clone() *RunRowLive {
	steps := make([]RunRowStep, 0, len(l.Steps))
	for _, step := range l.Steps {
		steps = append(steps, step.clone())
	}
	return &RunRowLive{Steps: steps, Console: append([]ConsoleEntry{}, l.Console...), EarlierConsole: l.EarlierConsole}
}

func (l *RunRowLive) has(step int) bool {
	return step >= 0 && step < len(l.Steps)
}

func (l *RunRowLive) match(step int, matches func(RunCheck) bool) int {
	for index, check := range l.Steps[step].Checks {
		if check.isUnmatched() && matches(check) {
			return index
		}
	}
	return -1
}

func (l *RunRowLive) append(step int, check RunCheck) int {
	check.State = runcheckstate.Waiting
	l.Steps[step].Checks = append(l.Steps[step].Checks, check)
	return len(l.Steps[step].Checks) - 1
}

// follow moves the running marker of a running step: the pm.sendRequest in flight, else the first waiting check
// after the last resolved one.
func (l *RunRowLive) follow(step int) {
	if l.Steps[step].State != runstepstate.Running {
		return
	}
	checks := l.Steps[step].Checks
	inFlight, lastResolved := false, -1
	for index, check := range checks {
		switch {
		case check.inFlight:
			inFlight = true
		case check.State == runcheckstate.Running:
			checks[index].State = runcheckstate.Waiting
		case check.isResolved():
			lastResolved = index
		}
	}
	if inFlight {
		return
	}
	for index := lastResolved + 1; index < len(checks); index++ {
		if checks[index].State == runcheckstate.Waiting {
			checks[index].State = runcheckstate.Running
			return
		}
	}
}
