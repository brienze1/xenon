package service

import "github.com/brienze1/xenon/internal/domain/entity"

type sendObserver interface {
	planned(steps func() []entity.RunRowStep)
	stepListed(step int, scan func() entity.ScriptScan)
	stepStarted(step int)
	stepFinished(step int, failed bool, tests []entity.TestResult)
	skipRest(from int)
	testRecorded(step int, test entity.TestResult)
	requestStarted(step int, method, url string) int
	requestFinished(step, check int, failed bool)
}

type unobservedSend struct{}

func (unobservedSend) planned(func() []entity.RunRowStep) {}

func (unobservedSend) stepListed(int, func() entity.ScriptScan) {}

func (unobservedSend) stepStarted(int) {}

func (unobservedSend) stepFinished(int, bool, []entity.TestResult) {}

func (unobservedSend) skipRest(int) {}

func (unobservedSend) testRecorded(int, entity.TestResult) {}

func (unobservedSend) requestStarted(int, string, string) int { return -1 }

func (unobservedSend) requestFinished(int, int, bool) {}
