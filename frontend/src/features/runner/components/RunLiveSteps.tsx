import type { RunCheck, RunRowLive, RunRowStep } from '@/platform/mappers/runner'
import { CHECK_STATE_LABELS, PHASE_LABELS, STEP_STATE_LABELS } from '@/features/runner/lib/labels'
import styles from './RunLiveSteps.module.css'

interface RunStepsProps {
  steps: readonly RunRowStep[]
  /** Shows each step's checks under it (the live view); a stopped row's stored steps have none. */
  checks?: boolean
}

/** The steps of a row in execution order, each with its state and, live, its pm.test and pm.sendRequest checks. */
export function RunSteps({ steps, checks = true }: RunStepsProps) {
  return (
    <ol className={styles.steps} aria-label="Steps">
      {steps.map((step, index) => (
        <li key={index} className={styles.step}>
          <p className={styles.stepLine} data-state={step.state}>
            <span role="img" aria-label={STEP_STATE_LABELS[step.state]} className={styles.marker} data-state={step.state} />
            <span className={styles.stepName} translate="no">
              {stepName(step)}
            </span>
            <span className={styles.stateLabel}>{STEP_STATE_LABELS[step.state]}</span>
          </p>
          {checks && step.checks.length > 0 ? (
            <ul className={styles.checks} aria-label={`Checks of ${stepName(step)}`}>
              {step.checks.map((check, at) => (
                <CheckLine key={at} check={check} />
              ))}
            </ul>
          ) : null}
        </li>
      ))}
    </ol>
  )
}

function CheckLine({ check }: { check: RunCheck }) {
  return (
    <li className={styles.check} data-state={check.state}>
      <span role="img" aria-label={CHECK_STATE_LABELS[check.state]} className={styles.marker} data-state={check.state} />
      <span className={styles.checkLabel} translate="no">
        {check.label}
      </span>
      <span className={styles.stateLabel}>{CHECK_STATE_LABELS[check.state]}</span>
      {check.error ? <span className={styles.checkError}>{check.error}</span> : null}
    </li>
  )
}

function stepName(step: RunRowStep): string {
  if (step.phase === 'request') {
    return PHASE_LABELS.request
  }
  return `${step.ownerName} · ${PHASE_LABELS[step.phase]}`
}

interface RunLiveStepsProps {
  live: RunRowLive
}

/** The expansion of the running row: its steps and checks so far, then its most recent console lines. */
export function RunLiveSteps({ live }: RunLiveStepsProps) {
  return (
    <div className={styles.live}>
      <RunSteps steps={live.steps} />
      {live.console.length > 0 ? (
        <div className={styles.consoleBlock}>
          {live.earlierConsole > 0 ? <p className={styles.earlier}>{live.earlierConsole} earlier lines</p> : null}
          <ul className={styles.console} aria-label="Console">
            {live.console.map((entry) => (
              <li key={entry.id} data-level={entry.level} translate="no">
                {entry.summary}
              </li>
            ))}
          </ul>
        </div>
      ) : null}
    </div>
  )
}
