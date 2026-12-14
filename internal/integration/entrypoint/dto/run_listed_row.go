package dto

import "github.com/brienze1/xenon/internal/domain/entity"

type RunListedRow struct {
	State string `json:"state"`
	RunPlannedRow
	Iteration   int `json:"iteration"`
	ResultIndex int `json:"result_index"`
}

func NewRunListedRow(row entity.RunListedRow) RunListedRow {
	return RunListedRow{RunPlannedRow: NewRunPlannedRow(row.RunPlannedRow), State: row.State.String(), Iteration: row.Iteration, ResultIndex: row.ResultIndex}
}
