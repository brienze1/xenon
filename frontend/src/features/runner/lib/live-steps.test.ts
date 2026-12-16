import { describe, expect, it } from 'vitest'
import type { RunCheck, RunCheckState, RunRowStep, RunStepState } from '@/platform/mappers/runner'
import { currentLine } from './live-steps'

const check = (state: RunCheckState): RunCheck => ({ kind: 'test', label: state, state, error: '', expected: true })
const step = (state: RunStepState, ...checks: RunCheckState[]): RunRowStep => ({ phase: 'pre_request', ownerKind: 'request', ownerName: 'R', state, checks: checks.map(check) })

describe('currentLine', () => {
  it.each([
    ['the running check', [step('passed', 'passed'), step('running', 'passed', 'running', 'waiting', 'passed')], { step: 1, check: 1 }],
    ['the last check that happened when none is running', [step('running', 'passed', 'done', 'failed', 'waiting')], { step: 0, check: 2 }],
    ['the step’s own line when no check happened', [step('running', 'waiting'), step('waiting')], { step: 0, check: -1 }],
    ['nothing between two steps', [step('passed', 'passed'), step('waiting')], null],
  ])('is %s', (_, steps, expected) => {
    expect(currentLine(steps)).toEqual(expected)
  })
})
