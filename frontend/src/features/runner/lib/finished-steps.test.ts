import { describe, expect, it } from 'vitest'
import type { TestResult, TestStatus } from '@/platform/mappers/request'
import type { RunRowResult } from '@/platform/mappers/runner'
import { runRow } from '@/features/runner/test-fixtures'
import { finishedSteps } from './finished-steps'
import { stepName } from './labels'

const test = (name: string, scriptLabel: string, status: TestStatus = 'passed'): TestResult => ({
  index: 0,
  name,
  status,
  errorMessage: status === 'failed' ? 'boom' : '',
  scriptLabel,
  async: false,
})
const failure = (scriptLabel: string) => ({
  kind: 'error',
  message: 'x',
  line: null,
  column: null,
  scriptLabel,
})
const unsent = { method: 'GET', url: '', headers: [], body: '' }

function lines(extra: Partial<RunRowResult>): string[] {
  return finishedSteps(runRow(0, extra)).flatMap((step) => [`${stepName(step)}=${step.state}`, ...step.checks.map(({ label, state, error }) => `- ${label}=${state}${error}`)])
}

describe('finishedSteps', () => {
  it.each<[string, Partial<RunRowResult>, string[]]>([
    ['only the request without tests', {}, ['Request=passed']],
    [
      'the tests under their scripts, around the request',
      {
        tests: [test('a', 'C · Pre-request'), test('b', 'R · Pre-request'), test('c', 'R · Post-response', 'failed'), test('d', 'R · Post-response', 'skipped')],
      },
      ['C · Pre-request=passed', '- a=passed', 'R · Pre-request=passed', '- b=passed', 'Request=passed', 'R · Post-response=passed', '- c=failedboom', '- d=skipped'],
    ],
    ['a script that broke as failed', { scriptErrors: [failure('R · Post-response')] }, ['Request=passed', 'R · Post-response=failed']],
    ['a request with no response as failed', { status: 0, outcome: 'error', error: 'timeout' }, ['Request=failed']],
    ['a request never sent as not run', { status: 0, outcome: 'skipped', sentRequest: unsent }, ['Request=not_run']],
    [
      'a stopped row’s steps once, with their tests',
      {
        outcome: 'cancelled',
        steps: [
          {
            phase: 'request',
            ownerKind: '',
            ownerName: '',
            state: 'passed',
            checks: [],
          },
          {
            phase: 'post_response',
            ownerKind: 'request',
            ownerName: 'R',
            state: 'stopped',
            checks: [],
          },
        ],
        tests: [test('a', 'R · Post-response')],
      },
      ['Request=passed', 'R · Post-response=stopped', '- a=passed'],
    ],
  ])('shows %s', (_, extra, expected) => {
    expect(lines(extra)).toEqual(expected)
  })
})
