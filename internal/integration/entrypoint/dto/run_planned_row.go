package dto

import "github.com/brienze1/xenon/internal/domain/entity"

type RunPlannedRow struct {
	Name       string   `json:"name"`
	Method     string   `json:"method"`
	AliasName  string   `json:"alias_name"`
	FolderPath []string `json:"folder_path"`
	Position   int      `json:"position"`
	Number     int      `json:"number"`
}

func NewRunPlannedRow(row entity.RunPlannedRow) RunPlannedRow {
	return RunPlannedRow{
		Position:   row.Position,
		Number:     row.Number,
		Name:       row.Name,
		Method:     row.Method,
		AliasName:  row.AliasName,
		FolderPath: append([]string{}, row.FolderPath...),
	}
}
