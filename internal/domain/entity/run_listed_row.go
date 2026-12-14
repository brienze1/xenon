package entity

import (
	"github.com/brienze1/xenon/internal/domain/enums"
)

// RunListedRow is one planned row of one iteration as the Runner lists it; ResultIndex points into Run.Rows when
// the row was executed, else it is -1.
type RunListedRow struct {
	State enums.RunRowState
	RunPlannedRow
	Iteration   int
	ResultIndex int
}

// ListRunRows lists every planned row of every iteration in the order the rows ran: executed, running, pending, or
// not run when a jump passed over it or its iteration ended without it; nil for a run without planned rows.
func ListRunRows(run Run) []RunListedRow {
	if len(run.Planned) == 0 {
		return nil
	}
	listed := make([]RunListedRow, 0, len(run.Planned)*max(run.Iterations(), 1))
	for iteration := range run.Iterations() {
		listing := newIterationListing(run, iteration)
		switch {
		case run.IsActive() && iteration > run.Progress.Iteration:
			listing.pendingFrom(0)
		case run.IsActive() && iteration == run.Progress.Iteration:
			listing.executed()
			listing.current(run.Progress)
		default:
			listing.executed()
			listing.notRunFrom(0)
		}
		listed = append(listed, listing.rows...)
	}
	return listed
}
