package model

import (
	"github.com/brienze1/xenon/internal/domain/entity"
	"github.com/brienze1/xenon/internal/domain/enums"
	"github.com/brienze1/xenon/internal/domain/enums/runstepphase"
	"github.com/brienze1/xenon/internal/domain/enums/runstepstate"
	"github.com/brienze1/xenon/internal/domain/enums/scriptownerkind"
)

// RunRowStep is a step of a row cancelled mid-way; its checks are not stored.
type RunRowStep struct {
	Phase     string   `json:"phase"`
	OwnerKind string   `json:"owner_kind"`
	OwnerName string   `json:"owner_name"`
	State     string   `json:"state"`
	Checks    []string `json:"checks"`
}

func NewRunRowStep(step entity.RunRowStep) RunRowStep {
	return RunRowStep{Phase: step.Phase.String(), OwnerKind: step.OwnerKind.String(), OwnerName: step.OwnerName, State: step.State.String(), Checks: []string{}}
}

func (r *RunRowStep) ToEntity() entity.RunRowStep {
	var ownerKind enums.ScriptOwnerKind
	if r.OwnerKind != "" {
		ownerKind = scriptownerkind.GetScriptOwnerKind(r.OwnerKind)
	}
	return entity.RunRowStep{
		Phase:     runstepphase.GetRunStepPhase(r.Phase),
		OwnerKind: ownerKind,
		OwnerName: r.OwnerName,
		State:     runstepstate.GetRunStepState(r.State),
		Checks:    []entity.RunCheck{},
	}
}
