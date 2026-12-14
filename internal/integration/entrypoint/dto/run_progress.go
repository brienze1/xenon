package dto

import "github.com/brienze1/xenon/internal/domain/entity"

type RunProgress struct {
	Metrics      *RunPerformanceMetrics `json:"metrics"`
	Live         *RunRowLive            `json:"live,omitempty"`
	CurrentName  string                 `json:"current_name"`
	RowStartedAt string                 `json:"row_started_at,omitempty"`
	CurrentRow   int                    `json:"current_row"`
	Iteration    int                    `json:"iteration"`
	Completed    int                    `json:"completed"`
	Planned      int                    `json:"planned"`
	TestsPassed  int                    `json:"tests_passed"`
	TestsFailed  int                    `json:"tests_failed"`
	Position     int                    `json:"position,omitempty"`
	ElapsedMs    int64                  `json:"elapsed_ms"`
}

func NewRunProgress(progress entity.RunProgress) RunProgress {
	return RunProgress{
		Metrics:      NewRunPerformanceMetrics(progress.Metrics),
		CurrentName:  progress.CurrentName,
		CurrentRow:   progress.CurrentRow,
		Iteration:    progress.Iteration,
		Completed:    progress.Completed,
		Planned:      progress.Planned,
		TestsPassed:  progress.TestsPassed,
		TestsFailed:  progress.TestsFailed,
		ElapsedMs:    progress.ElapsedMs,
		Position:     progress.Position,
		Live:         NewRunRowLive(progress.Live),
		RowStartedAt: runTime(progress.RowStartedAt),
	}
}
