package dto

import (
	"time"

	"github.com/brienze1/xenon/internal/domain/entity"
)

type RunProgress struct {
	Metrics      *RunPerformanceMetrics `json:"metrics"`
	Live         *RunRowLive            `json:"live"`
	CurrentName  string                 `json:"current_name"`
	RowStartedAt string                 `json:"row_started_at"`
	CurrentRow   int                    `json:"current_row"`
	Iteration    int                    `json:"iteration"`
	Completed    int                    `json:"completed"`
	Planned      int                    `json:"planned"`
	TestsPassed  int                    `json:"tests_passed"`
	TestsFailed  int                    `json:"tests_failed"`
	Position     int                    `json:"position"`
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
		RowStartedAt: progressTime(progress.RowStartedAt),
	}
}

func progressTime(at time.Time) string {
	if at.IsZero() {
		return ""
	}
	return at.UTC().Format("2006-01-02T15:04:05.000Z")
}
