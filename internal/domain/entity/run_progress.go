package entity

import "time"

// RunProgress tracks a run; Position is the plan position of the running row, or where the iteration continues
// between rows, and Live is the running row's live state.
type RunProgress struct {
	RowStartedAt time.Time
	Metrics      *PerformanceMetrics
	Live         *RunRowLive
	CurrentName  string
	CurrentRow   int
	Iteration    int
	Completed    int
	Planned      int
	TestsPassed  int
	TestsFailed  int
	Position     int
	ElapsedMs    int64
}

func NewRunProgress(planned int) RunProgress {
	return RunProgress{Planned: planned}
}

func (r RunProgress) Starting(row RunPlanRow, position, iteration int, at time.Time) RunProgress {
	r.CurrentRow = row.Number
	r.CurrentName = row.Name
	r.Iteration = iteration
	r.Position = position
	r.RowStartedAt = at
	r.Live = NewRunRowLive()
	return r
}

func (r RunProgress) IsRowRunning() bool {
	return !r.RowStartedAt.IsZero()
}

func (r RunProgress) After(row RunRowResult) RunProgress {
	tests := NewTestSummary(row.Tests)
	r.Completed++
	r.RowStartedAt = time.Time{}
	r.Live = nil
	r.TestsPassed += tests.Passed
	r.TestsFailed += tests.Failed
	return r
}

func (r RunProgress) Measured(metrics PerformanceMetrics) RunProgress {
	r.Metrics = &metrics
	r.Completed = metrics.Requests
	r.Planned = metrics.Requests
	return r
}
