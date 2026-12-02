import { useEffect, useId, useRef, useState, useTransition, type KeyboardEvent } from 'react'
import { useEnvironmentsStore } from '@/features/environments/store'
import { useWorkspacesStore } from '@/features/workspaces/store'
import type { AppError } from '@/platform/errors'
import type { EditableScope, VariableInspection, VariableUsage } from '@/platform/mappers/inspection'
import { useFitHeight } from '@/shared/hooks/use-fit-height'
import { withNextStep } from '@/shared/lib/next-step'
import { NoTranslateText } from '@/shared/ui/no-translate/NoTranslateText'
import styles from './VariableCard.module.css'

interface VariableCardProps {
  name: string
  close: () => void
  /** The inspection of the fields the card was opened from (a request tab's, or a collection/folder's auth). */
  inspection: VariableInspection | null
  /** Inspects those fields again after the variable changed. */
  onChanged: () => Promise<void>
  /** Offers "Variables in request →" (the side panel lists a request's variables only). */
  showRequestLink: boolean
}

interface Target {
  scope: EditableScope
  badge: string
  label: string
  /** Shown instead when the request has no such scope. */
  unavailable: string
}

const TARGETS: readonly Target[] = [
  { scope: 'environment', badge: 'E', label: 'Environment', unavailable: 'No active environment' },
  { scope: 'collection', badge: 'C', label: 'Collection', unavailable: 'No parent collection' },
  { scope: 'globals', badge: 'G', label: 'Globals', unavailable: 'No globals' },
]

const NEXT_STEP = 'Check the name and value, then try again.'

/** Grows the value box with its text, like Postman's, up to a few lines. */
const MAX_LINES = 6

function isEditableScope(scope: string): scope is EditableScope {
  return scope === 'environment' || scope === 'collection' || scope === 'globals'
}

function targetOf(scope: EditableScope): Target {
  return TARGETS.find((target) => target.scope === scope) as Target
}

function useEnvironmentName(): string | null {
  return useEnvironmentsStore((state) => state.environments.find((environment) => environment.id === state.activeId)?.name ?? null)
}

function scopeName(target: Target, environmentName: string | null): string {
  return target.scope === 'environment' && environmentName ? `${target.label}: ${environmentName}` : target.label
}

function showVariablesInRequest(close: () => void) {
  useWorkspacesStore.getState().setLayout({ rightPanelVisible: true, rightPanelView: 'variables' })
  close()
}

function Failure({ error }: { error: AppError }) {
  return (
    <p role="alert" className={styles.error}>
      <NoTranslateText text={withNextStep(error.description || error.code, NEXT_STEP)} terms={[error.code]} />
    </p>
  )
}

/**
 * The hover card of a `{{variable}}`, like Postman's: a defined one shows its current value to edit in place and where
 * it comes from; an undefined one takes a value and the scope to add it to.
 */
export function VariableCard({ name, close, inspection, onChanged, showRequestLink }: VariableCardProps) {
  const usage = inspection?.variables.find((variable) => variable.name === name)
  const headingId = useId()
  const defined = usage !== undefined && usage.status !== 'unresolved' && isEditableScope(usage.scope)
  return (
    <section aria-labelledby={headingId} className={styles.card}>
      <p id={headingId} className={styles.heading}>
        <code translate="no">{`{{${name}}}`}</code>
        {defined ? null : (
          <>
            {' '}
            <span className={styles.muted}>is not defined</span>
          </>
        )}
      </p>
      {defined ? (
        <DefinedVariable
          key={`${usage.scope}:${usage.displayValue}`}
          table={inspection?.scopes[usage.scope as EditableScope]}
          usage={usage}
          close={close}
          onChanged={onChanged}
          showRequestLink={showRequestLink}
        />
      ) : (
        <NewVariable scopes={inspection?.scopes} name={name} onChanged={onChanged} />
      )}
    </section>
  )
}

interface DefinedVariableProps {
  /** The table the variable comes from, if the fields can edit it. */
  table: string | undefined
  usage: VariableUsage
  close: () => void
  onChanged: () => Promise<void>
  showRequestLink: boolean
}

/** The current value (this machine's, never written to the workspace files), saved on Enter or when focus leaves. */
function DefinedVariable({ table, usage, close, onChanged, showRequestLink }: DefinedVariableProps) {
  const setCurrentValue = useEnvironmentsStore((state) => state.setCurrentValue)
  const openPassphrase = useEnvironmentsStore((state) => state.openPassphrase)
  const environmentName = useEnvironmentName()
  const shown = usage.secret ? '' : usage.displayValue
  const [draft, setDraft] = useState(shown)
  const [failure, setFailure] = useState<AppError | null>(null)
  const [saving, startSave] = useTransition()
  const target = targetOf(usage.scope as EditableScope)
  const locked = usage.status === 'locked_secret'
  const valueRef = useRef<HTMLTextAreaElement>(null)
  useFitHeight(valueRef, draft, MAX_LINES)

  // The value the variable has now: an edit equal to it needs no save. A secret's is never known here, so it starts empty.
  const committed = useRef(shown)
  const unsaved = useRef<{ table: string | undefined; draft: string }>({ table, draft })

  useEffect(() => {
    unsaved.current = { table, draft }
  }, [table, draft])

  // The card is removed when the pointer leaves or a press lands elsewhere, without a blur: keep what was typed.
  useEffect(
    () => () => {
      const pending = unsaved.current
      if (pending.table !== undefined && pending.draft !== committed.current && !(usage.secret && pending.draft === '')) {
        void setCurrentValue(pending.table, usage.name, pending.draft).then((error) => (error === null ? onChanged() : undefined))
      }
    },
    [onChanged, setCurrentValue, usage.name, usage.secret],
  )

  function save() {
    if (table === undefined || draft === committed.current || (usage.secret && draft === '')) {
      return
    }
    const value = draft
    committed.current = value
    startSave(async () => {
      const error = await setCurrentValue(table, usage.name, value)
      setFailure(error)
      if (error === null) {
        await onChanged()
      } else {
        committed.current = shown
      }
    })
  }

  function onKeyDown(event: KeyboardEvent<HTMLTextAreaElement>) {
    if (event.key === 'Enter' && !event.shiftKey) {
      event.preventDefault()
      save()
    }
  }

  return (
    <>
      {locked ? (
        <button type="button" className={styles.link} onClick={() => openPassphrase('unlock')}>
          Unlock the vault to use this secret
        </button>
      ) : (
        <textarea
          ref={valueRef}
          name="variable-value"
          rows={1}
          autoComplete="off"
          spellCheck={false}
          translate="no"
          aria-label={`Value of ${usage.name}`}
          className={styles.value}
          placeholder={usage.secret ? (usage.status === 'missing_secret' ? 'No value on this machine — enter one…' : 'Secret — type to replace…') : 'Enter value…'}
          value={draft}
          disabled={saving}
          onChange={(event) => setDraft(event.target.value)}
          onKeyDown={onKeyDown}
          onBlur={save}
        />
      )}
      {failure ? <Failure error={failure} /> : null}
      <div className={styles.footer}>
        <span className={styles.source}>
          <span aria-hidden="true" className={styles[target.scope]}>
            {target.badge}
          </span>
          <span translate="no">{scopeName(target, environmentName)}</span>
        </span>
        {showRequestLink ? (
          <button type="button" className={styles.link} onClick={() => showVariablesInRequest(close)}>
            Variables in request →
          </button>
        ) : null}
      </div>
    </>
  )
}

interface NewVariableProps {
  scopes: VariableInspection['scopes'] | undefined
  name: string
  onChanged: () => Promise<void>
}

/** A value and the scopes it can be added to; once added the card turns into the defined variable's. */
function NewVariable({ scopes, name, onChanged }: NewVariableProps) {
  const addVariable = useEnvironmentsStore((state) => state.addVariable)
  const environmentName = useEnvironmentName()
  const [value, setValue] = useState('')
  const [failure, setFailure] = useState<AppError | null>(null)
  const [adding, startAdd] = useTransition()
  const valueRef = useRef<HTMLTextAreaElement>(null)
  useFitHeight(valueRef, value, MAX_LINES)

  function add(scope: EditableScope) {
    const table = scopes?.[scope]
    if (table === undefined) {
      return
    }
    startAdd(async () => {
      const error = await addVariable(table, name, value, false)
      setFailure(error)
      if (error === null) {
        await onChanged()
      }
    })
  }

  return (
    <>
      <textarea
        ref={valueRef}
        name="new-variable-value"
        rows={1}
        autoComplete="off"
        spellCheck={false}
        translate="no"
        aria-label={`Value of ${name}`}
        className={styles.value}
        placeholder="Enter value…"
        value={value}
        onChange={(event) => setValue(event.target.value)}
      />
      <p className={styles.muted}>Add to</p>
      <ul className={styles.targets} aria-label={`Add ${name} to`}>
        {TARGETS.map((target) => {
          const available = scopes?.[target.scope] !== undefined
          return (
            <li key={target.scope}>
              <button type="button" className={styles.target} disabled={!available || adding} onClick={() => add(target.scope)}>
                <span aria-hidden="true" className={styles[target.scope]}>
                  {target.badge}
                </span>
                <span translate="no">{available ? scopeName(target, environmentName) : target.unavailable}</span>
              </button>
            </li>
          )
        })}
      </ul>
      {failure ? <Failure error={failure} /> : null}
    </>
  )
}
