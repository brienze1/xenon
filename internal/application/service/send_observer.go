package service

import "github.com/brienze1/xenon/internal/domain/entity"

// sendObserver follows the steps of a send as they happen: its scripts, the request and their checks.
type sendObserver interface {
	planned(steps []entity.RunRowStep)
	stepStarted(step int)
	stepFinished(step int, failed bool, tests []entity.TestResult)
	skipRest(from int)
	testRecorded(step int, test entity.TestResult)
	requestStarted(step int, method, url string) int
	requestFinished(step, check int, failed bool)
}

type unobservedSend struct{}

func (unobservedSend) planned([]entity.RunRowStep) {}

func (unobservedSend) stepStarted(int) {}

func (unobservedSend) stepFinished(int, bool, []entity.TestResult) {}

func (unobservedSend) skipRest(int) {}

func (unobservedSend) testRecorded(int, entity.TestResult) {}

func (unobservedSend) requestStarted(int, string, string) int { return -1 }

func (unobservedSend) requestFinished(int, int, bool) {}
