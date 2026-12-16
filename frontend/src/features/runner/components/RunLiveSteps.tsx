import { useEffect, useId, useState } from 'react'
import type { RunCheck, RunRowLive, RunRowStep } from '@/platform/mappers/runner'
import { CHECK_STATE_LABELS, PHASE_LABELS, STEP_STATE_LABELS } from '@/features/runner/lib/labels'
import { currentLine, type CurrentLine } from '@/features/runner/lib/live-steps'
import styles from './RunLiveSteps.module.css'

interface RunStepsProps {
  steps: readonly RunRowStep[]
  /** Shows each step's checks under it (the live view); a stopped row's stored steps have none. */
  checks?: boolean
  /** Called after a fold of Not run checks opens or closes. */
  onFold?: () => void
}

/** The steps of a row in execution order, each with its state and, live, its pm.test and pm.sendRequest checks. */
export function RunSteps({ steps, checks = true, onFold }: RunStepsProps) {
  const current = currentLine(steps)
  return (
    <ol className={styles.steps} aria-label="Steps">
      {steps.map((step, index) => (
        <li key={index} className={styles.step}>
          <p className={styles.stepLine} data-state={step.state} data-current={isCurrent(current, index, -1)}>
            <span role="img" aria-label={STEP_STATE_LABELS[step.state]} className={styles.marker} data-state={step.state} />
            <span className={styles.stepName} translate="no">
              {stepName(step)}
            </span>
            <span className={styles.stateLabel}>{STEP_STATE_LABELS[step.state]}</span>
          </p>
          {checks && step.checks.length > 0 ? (
            <ul className={styles.checks} aria-label={`Checks of ${stepName(step)}`}>
              {step.checks.map((check, at) => (check.state === 'not_run' ? null : <CheckLine key={at} check={check} current={isCurrent(current, index, at)} />))}
              <NotRunChecks checks={step.checks.filter((check) => check.state === 'not_run')} label={`Not run checks of ${stepName(step)}`} onFold={onFold} />
            </ul>
          ) : null}
        </li>
      ))}
    </ol>
  )
}

interface NotRunChecksProps {
  checks: readonly RunCheck[]
  label: string
  onFold?: () => void
}

/** FR-008 of XEN-027: the checks of a step that never ran, folded into one line. */
function NotRunChecks({ checks, label, onFold }: NotRunChecksProps) {
  const [open, setOpen] = useState(false)
  const listId = useId()

  useEffect(() => {
    onFold?.()
  }, [open, onFold])

  if (checks.length === 0) {
    return null
  }
  return (
    <li>
      <button type="button" aria-expanded={open} aria-controls={open ? listId : undefined} className={styles.fold} onClick={() => setOpen(!open)}>
        <svg viewBox="0 0 16 16" aria-hidden="true" className={styles.foldIcon}>
          <path d="M6 4l4 4-4 4" />
        </svg>
        {checks.length} not run
      </button>
      {open ? (
        <ul id={listId} className={styles.checks} aria-label={label}>
          {checks.map((check, at) => (
            <CheckLine key={at} check={check} />
          ))}
        </ul>
      ) : null}
    </li>
  )
}

function CheckLine({ check, current }: { check: RunCheck; current?: true }) {
  return (
    <li className={styles.check} data-state={check.state} data-current={current}>
      <span role="img" aria-label={CHECK_STATE_LABELS[check.state]} className={styles.marker} data-state={check.state} />
      <span className={styles.checkLabel} translate="no">
        {check.label}
      </span>
      <span className={styles.stateLabel}>{CHECK_STATE_LABELS[check.state]}</span>
      {check.error ? <span className={styles.checkError}>{check.error}</span> : null}
    </li>
  )
}

function isCurrent(current: CurrentLine | null, step: number, check: number): true | undefined {
  return current?.step === step && current.check === check ? true : undefined
}

function stepName(step: RunRowStep): string {
  if (step.phase === 'request') {
    return PHASE_LABELS.request
  }
  return `${step.ownerName} · ${PHASE_LABELS[step.phase]}`
}

interface RunLiveStepsProps {
  live: RunRowLive
  onFold?: () => void
}

/** The expansion of the running row: its steps and checks so far, then its most recent console lines. */
export function RunLiveSteps({ live, onFold }: RunLiveStepsProps) {
  return (
    <div className={styles.live}>
      <RunSteps steps={live.steps} onFold={onFold} />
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
