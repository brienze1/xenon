package entity

import (
	"github.com/brienze1/xenon/internal/domain/enums"
	"github.com/brienze1/xenon/internal/domain/enums/runrowstate"
)

type iterationListing struct {
	executes  map[int]bool
	listed    map[int]bool
	rows      []RunListedRow
	run       Run
	iteration int
	previous  int
}

func newIterationListing(run Run, iteration int) *iterationListing {
	executes := map[int]bool{}
	for _, row := range run.Rows {
		if row.Iteration == iteration {
			executes[row.Position] = true
		}
	}
	return &iterationListing{run: run, iteration: iteration, executes: executes, listed: map[int]bool{}, previous: -1}
}

func (l *iterationListing) executed() {
	for index, row := range l.run.Rows {
		if row.Iteration != l.iteration {
			continue
		}
		l.notRunBefore(row.Position)
		l.list(row.Position, runrowstate.Executed, index)
		l.previous = row.Position
	}
}

func (l *iterationListing) current(progress RunProgress) {
	l.notRunBefore(progress.Position)
	if !progress.IsRowRunning() {
		l.pendingFrom(progress.Position)
		return
	}
	l.list(progress.Position, runrowstate.Running, -1)
	l.pendingFrom(progress.Position + 1)
}

func (l *iterationListing) notRunBefore(position int) {
	for skipped := l.previous + 1; skipped < position; skipped++ {
		if !l.executes[skipped] && !l.listed[skipped] {
			l.list(skipped, runrowstate.NotRun, -1)
		}
	}
}

func (l *iterationListing) notRunFrom(position int) {
	for skipped := position; skipped < len(l.run.Planned); skipped++ {
		if !l.listed[skipped] {
			l.list(skipped, runrowstate.NotRun, -1)
		}
	}
}

func (l *iterationListing) pendingFrom(position int) {
	for pending := max(position, 0); pending < len(l.run.Planned); pending++ {
		l.list(pending, runrowstate.Pending, -1)
	}
}

func (l *iterationListing) list(position int, state enums.RunRowState, resultIndex int) {
	if position < 0 || position >= len(l.run.Planned) {
		return
	}
	l.listed[position] = true
	l.rows = append(l.rows, RunListedRow{RunPlannedRow: l.run.Planned[position], State: state, Iteration: l.iteration, ResultIndex: resultIndex})
}
