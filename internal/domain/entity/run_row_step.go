package entity

import (
	"github.com/brienze1/xenon/internal/domain/enums"
	"github.com/brienze1/xenon/internal/domain/enums/runstepphase"
	"github.com/brienze1/xenon/internal/domain/enums/runstepstate"
)

// RunRowStep is one script or the request itself in the steps of a running row.
type RunRowStep struct {
	Phase     enums.RunStepPhase
	OwnerKind enums.ScriptOwnerKind
	State     enums.RunStepState
	OwnerName string
	Checks    []RunCheck
	recorded  int
}

// NewRunRowSteps lists the pre-request scripts, the request and the post-response scripts of a row, all waiting.
func NewRunRowSteps(pre, post []ScriptScanned) []RunRowStep {
	steps := make([]RunRowStep, 0, len(pre)+len(post)+1)
	for _, scanned := range pre {
		steps = append(steps, newScriptStep(runstepphase.PreRequest, scanned))
	}
	steps = append(steps, RunRowStep{Phase: runstepphase.Request, State: runstepstate.Waiting, Checks: []RunCheck{}})
	for _, scanned := range post {
		steps = append(steps, newScriptStep(runstepphase.PostResponse, scanned))
	}
	return steps
}

func newScriptStep(phase enums.RunStepPhase, scanned ScriptScanned) RunRowStep {
	return RunRowStep{
		Phase:     phase,
		OwnerKind: scanned.Script.OwnerKind,
		OwnerName: scanned.Script.OwnerName,
		State:     runstepstate.Waiting,
		Checks:    NewRunChecks(scanned.Scan),
	}
}

func (s RunRowStep) clone() RunRowStep {
	s.Checks = append([]RunCheck{}, s.Checks...)
	return s
}
