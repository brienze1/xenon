package dto

import "github.com/brienze1/xenon/internal/domain/entity"

// RunnerRun is a run as the Runner tab reads it: the run with its planned rows and their listing.
type RunnerRun struct {
	Planned []RunPlannedRow `json:"planned"`
	Listing []RunListedRow  `json:"listing"`
	Run
}

func NewRunnerRun(run entity.Run) RunnerRun {
	planned := make([]RunPlannedRow, 0, len(run.Planned))
	for _, row := range run.Planned {
		planned = append(planned, NewRunPlannedRow(row))
	}
	listed := entity.ListRunRows(run)
	listing := make([]RunListedRow, 0, len(listed))
	for _, row := range listed {
		listing = append(listing, NewRunListedRow(row))
	}
	return RunnerRun{Run: NewRun(run), Planned: planned, Listing: listing}
}
