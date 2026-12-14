package entity

import (
	"strings"
	"testing"
	"time"

	"github.com/brienze1/xenon/internal/domain/enums/runstatus"
	"github.com/brienze1/xenon/internal/domain/enums/runtype"
)

func listingRun(iterations int, status string, rows ...RunRowResult) Run {
	config := NewRunConfig()
	config.Type = runtype.Functional
	config.Functional.Iterations = iterations
	run := NewRun("r", RunTarget{}, config, 0, time.Now())
	run.Plan([]RunPlanRow{{Name: "A"}, {Name: "B"}, {Name: "C"}})
	run.Rows = rows
	if status != "running" {
		run.Status = runstatus.Completed
	}
	return run
}

func executedRow(iteration, position int) RunRowResult {
	return RunRowResult{Iteration: iteration, Position: position}
}

func listingOf(rows []RunListedRow) string {
	parts := make([]string, 0, len(rows))
	for _, row := range rows {
		parts = append(parts, row.Name+":"+row.State.String())
	}
	return strings.Join(parts, " ")
}

func TestListRunRows(t *testing.T) {
	running := func(run Run, iteration, position int) Run {
		run.Progress.Iteration, run.Progress.Position, run.Progress.RowStartedAt = iteration, position, time.Now()
		return run
	}
	between := func(run Run, iteration, position int) Run {
		run.Progress.Iteration, run.Progress.Position = iteration, position
		return run
	}
	cases := []struct {
		name string
		run  Run
		want string
	}{
		{"plain finished run", listingRun(1, "done", executedRow(0, 0), executedRow(0, 1), executedRow(0, 2)), "A:executed B:executed C:executed"},
		{"running row with pending rows and iterations", running(listingRun(2, "running", executedRow(0, 0)), 0, 1), "A:executed B:running C:pending A:pending B:pending C:pending"},
		{"paused between rows", between(listingRun(1, "running", executedRow(0, 0)), 0, 1), "A:executed B:pending C:pending"},
		{"forward jump", listingRun(1, "done", executedRow(0, 0), executedRow(0, 2)), "A:executed B:not_run C:executed"},
		{"backward jump", listingRun(1, "done", executedRow(0, 0), executedRow(0, 1), executedRow(0, 2), executedRow(0, 1), executedRow(0, 2)), "A:executed B:executed C:executed B:executed C:executed"},
		{"backward jump while running", between(listingRun(1, "running", executedRow(0, 0), executedRow(0, 1), executedRow(0, 2)), 0, 1), "A:executed B:executed C:executed B:pending C:pending"},
		{"jump target runs later", listingRun(1, "done", executedRow(0, 0), executedRow(0, 2), executedRow(0, 1)), "A:executed C:executed B:executed"},
		{"stopped run", listingRun(2, "done", executedRow(0, 0), executedRow(0, 1)), "A:executed B:executed C:not_run A:not_run B:not_run C:not_run"},
		{"unknown jump target ends the iteration", listingRun(2, "done", executedRow(0, 0), executedRow(1, 0), executedRow(1, 1), executedRow(1, 2)), "A:executed B:not_run C:not_run A:executed B:executed C:executed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := listingOf(ListRunRows(tc.run)); got != tc.want {
				t.Errorf("ListRunRows() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestListRunRowsPointsAtResults(t *testing.T) {
	rows := ListRunRows(listingRun(1, "done", executedRow(0, 0), executedRow(0, 2)))
	if rows[0].ResultIndex != 0 || rows[1].ResultIndex != -1 || rows[2].ResultIndex != 1 || rows[2].Position != 2 {
		t.Errorf("rows = %+v", rows)
	}
}

func TestListRunRowsWithoutPlannedRows(t *testing.T) {
	run := listingRun(1, "done", executedRow(0, 0))
	run.Planned = nil
	if rows := ListRunRows(run); rows != nil {
		t.Errorf("rows = %+v, want nil", rows)
	}
}
