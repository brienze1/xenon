package dto

import "github.com/brienze1/xenon/internal/domain/entity"

type RunRowStep struct {
	Phase     string     `json:"phase"`
	OwnerKind string     `json:"owner_kind"`
	OwnerName string     `json:"owner_name"`
	State     string     `json:"state"`
	Checks    []RunCheck `json:"checks"`
}

func NewRunRowStep(step entity.RunRowStep) RunRowStep {
	checks := make([]RunCheck, 0, len(step.Checks))
	for _, check := range step.Checks {
		checks = append(checks, NewRunCheck(check))
	}
	return RunRowStep{Phase: step.Phase.String(), OwnerKind: step.OwnerKind.String(), OwnerName: step.OwnerName, State: step.State.String(), Checks: checks}
}

func NewRunRowSteps(steps []entity.RunRowStep) []RunRowStep {
	result := make([]RunRowStep, 0, len(steps))
	for _, step := range steps {
		result = append(result, NewRunRowStep(step))
	}
	return result
}
