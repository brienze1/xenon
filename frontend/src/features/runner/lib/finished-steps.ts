import type { RunCheck, RunRowResult, RunRowStep, RunStepPhase, RunStepState } from '@/platform/mappers/runner'
import type { TestResult } from '@/platform/mappers/request'
import { PHASE_LABELS, stepName } from './labels'

const LABEL_SEPARATOR = ' · '

/** FR-012 and FR-013 of XEN-028: a finished row's steps as the live view shows them, each with its recorded tests. */
export function finishedSteps(row: RunRowResult): RunRowStep[] {
  const steps = row.steps.length > 0 ? row.steps.map((step) => ({ ...step, checks: [...step.checks] })) : [requestStep(row)]
  for (const test of row.tests) {
    stepOf(steps, test.scriptLabel).checks.push(checkOf(test))
  }
  for (const { scriptLabel } of row.scriptErrors) {
    stepOf(steps, scriptLabel).state = 'failed'
  }
  return steps
}

function stepOf(steps: RunRowStep[], label: string): RunRowStep {
  const found = steps.find((step) => step.phase !== 'request' && stepName(step) === label)
  if (found) {
    return found
  }
  const step = scriptStep(label)
  if (step.phase === 'pre_request') {
    steps.splice(
      steps.findIndex(({ phase }) => phase === 'request'),
      0,
      step,
    )
  } else {
    steps.push(step)
  }
  return step
}

function scriptStep(label: string): RunRowStep {
  const preRequest = label.endsWith(LABEL_SEPARATOR + PHASE_LABELS.pre_request)
  const phase: RunStepPhase = preRequest ? 'pre_request' : 'post_response'
  const ownerName = label.endsWith(LABEL_SEPARATOR + PHASE_LABELS[phase]) ? label.slice(0, -(LABEL_SEPARATOR + PHASE_LABELS[phase]).length) : label
  return { phase, ownerKind: '', ownerName, state: 'passed', checks: [] }
}

function requestStep(row: RunRowResult): RunRowStep {
  return {
    phase: 'request',
    ownerKind: '',
    ownerName: '',
    state: requestState(row),
    checks: [],
  }
}

function requestState({ status, sentRequest }: RunRowResult): RunStepState {
  if (status > 0) {
    return 'passed'
  }
  return sentRequest.url === '' ? 'not_run' : 'failed'
}

function checkOf({ name, status, errorMessage }: TestResult): RunCheck {
  return {
    kind: 'test',
    label: name,
    state: status,
    error: errorMessage,
    expected: true,
  }
}
