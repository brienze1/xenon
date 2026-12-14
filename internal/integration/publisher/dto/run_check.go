package dto

import "github.com/brienze1/xenon/internal/domain/entity"

type RunCheck struct {
	Kind     string `json:"kind"`
	Label    string `json:"label"`
	State    string `json:"state"`
	Error    string `json:"error"`
	Expected bool   `json:"expected"`
}

func NewRunCheck(check entity.RunCheck) RunCheck {
	return RunCheck{Kind: check.Kind.String(), Label: check.Label, State: check.State.String(), Error: check.Error, Expected: check.Expected}
}
