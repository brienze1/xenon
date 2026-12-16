import type { RunCheckState, RunRowStep } from '@/platform/mappers/runner'

const HAPPENED: ReadonlySet<RunCheckState> = new Set(['passed', 'failed', 'skipped', 'done'])

/** The line of a running row to keep in view; check is -1 for the step's own line. */
export interface CurrentLine {
  step: number
  check: number
}

/** FR-006 of XEN-027: the running step's running check, else its last check that happened, else the step itself. */
export function currentLine(steps: readonly RunRowStep[]): CurrentLine | null {
  const step = steps.findIndex(({ state }) => state === 'running')
  if (step < 0) {
    return null
  }
  const checks = steps[step]?.checks ?? []
  const running = checks.findIndex(({ state }) => state === 'running')
  return { step, check: running >= 0 ? running : checks.map(({ state }) => HAPPENED.has(state)).lastIndexOf(true) }
}
