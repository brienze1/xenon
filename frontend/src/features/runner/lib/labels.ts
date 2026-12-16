import type { RunCheckState, RunRowOutcome, RunRowState, RunRowStep, RunStatus, RunStepPhase, RunStepState, RunType } from '@/platform/mappers/runner'

export const STATUS_LABELS: Record<RunStatus, string> = {
  running: 'Running',
  paused: 'Paused',
  completed: 'Completed',
  stopped: 'Stopped',
  stopped_on_error: 'Stopped on error',
}

export const TYPE_LABELS: Record<RunType, string> = { functional: 'Functional', performance: 'Performance' }

export const OUTCOME_LABELS: Record<RunRowOutcome, string> = {
  passed: 'Passed',
  failed: 'Failed',
  skipped: 'Skipped',
  error: 'Error',
  cancelled: 'Cancelled',
}

/** How the finish toast names the status: "<target> run completed · …". */
export const FINISHED_LABELS: Record<RunStatus, string> = {
  running: 'running',
  paused: 'paused',
  completed: 'completed',
  stopped: 'stopped',
  stopped_on_error: 'stopped on error',
}

/** The listing states of a row that has no outcome yet. */
export const STATE_LABELS: Record<Exclude<RunRowState, 'executed'>, string> = { pending: 'Pending', running: 'Running', not_run: 'Not run' }

export const PHASE_LABELS: Record<RunStepPhase, string> = { pre_request: 'Pre-request', request: 'Request', post_response: 'Post-response' }

export const STEP_STATE_LABELS: Record<RunStepState, string> = {
  waiting: 'Waiting',
  running: 'Running',
  passed: 'Passed',
  failed: 'Failed',
  not_run: 'Not run',
  stopped: 'Stopped here',
}

export const CHECK_STATE_LABELS: Record<RunCheckState, string> = {
  waiting: 'Waiting',
  running: 'Running',
  passed: 'Passed',
  failed: 'Failed',
  skipped: 'Skipped',
  done: 'Done',
  not_run: 'Not run',
}

export function stepName({ phase, ownerName }: RunRowStep): string {
  return phase === 'request' ? PHASE_LABELS.request : `${ownerName} · ${PHASE_LABELS[phase]}`
}
