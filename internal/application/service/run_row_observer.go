package service

import (
	"context"

	"github.com/brienze1/xenon/internal/domain/entity"
)

// rowObserver keeps the live state of a functional run's running row and publishes each change; it stops
// following the row once the run is stopped, so the row keeps the step it stopped at.
type rowObserver struct {
	ctx      context.Context
	executor *runExecutor
	run      functionalRun
}

func newRowObserver(ctx context.Context, executor *runExecutor, run functionalRun) *rowObserver {
	return &rowObserver{ctx: ctx, executor: executor, run: run}
}

func (o *rowObserver) planned(steps []entity.RunRowStep) {
	o.live(func(live *entity.RunRowLive) { live.Plan(steps) })
}

func (o *rowObserver) stepStarted(step int) {
	o.live(func(live *entity.RunRowLive) { live.StartStep(step) })
}

func (o *rowObserver) stepFinished(step int, failed bool, tests []entity.TestResult) {
	o.live(func(live *entity.RunRowLive) { live.FinishStep(step, failed, tests) })
}

func (o *rowObserver) skipRest(from int) {
	o.live(func(live *entity.RunRowLive) { live.SkipRest(from) })
}

func (o *rowObserver) testRecorded(step int, test entity.TestResult) {
	o.live(func(live *entity.RunRowLive) { live.RecordTest(step, test) })
}

func (o *rowObserver) requestStarted(step int, method, url string) int {
	check := -1
	o.live(func(live *entity.RunRowLive) { check = live.StartRequest(step, method, url) })
	return check
}

func (o *rowObserver) requestFinished(step, check int, failed bool) {
	o.live(func(live *entity.RunRowLive) { live.FinishRequest(step, check, failed) })
}

func (o *rowObserver) logged(entry entity.ConsoleEntry) {
	o.live(func(live *entity.RunRowLive) { live.Log(entry) })
}

// stopped is the live state of the row when the run stopped.
func (o *rowObserver) stopped() *entity.RunRowLive {
	if o == nil {
		return nil
	}
	active, found := o.executor.findActiveRuns.FindById(context.WithoutCancel(o.ctx), o.run.target.LocalID, o.run.id)
	if !found {
		return nil
	}
	return active.Progress.Live
}

func (o *rowObserver) live(change func(*entity.RunRowLive)) {
	if o.ctx.Err() != nil {
		return
	}
	o.executor.changeAndPublish(context.WithoutCancel(o.ctx), o.run, func(active *entity.Run) { active.ChangeLive(change) })
}
