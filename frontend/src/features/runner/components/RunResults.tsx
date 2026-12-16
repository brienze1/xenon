import { useVirtualizer } from '@tanstack/react-virtual'
import { useCallback, useMemo, useRef, useState } from 'react'
import type { Run, RunRowLive, RunRowResult } from '@/platform/mappers/runner'
import { cn } from '@/shared/lib/cn'
import { formatDateTime } from '@/shared/lib/date-format'
import { formatBytes } from '@/shared/lib/format-bytes'
import { formatDuration } from '@/shared/lib/format-duration'
import { Banner } from '@/shared/ui/banner/Banner'
import { Button } from '@/shared/ui/button/Button'
import { Dropdown } from '@/shared/ui/dropdown/Dropdown'
import { MethodBadge } from '@/shared/ui/method-badge/MethodBadge'
import { OUTCOME_LABELS, STATE_LABELS, STATUS_LABELS } from '@/features/runner/lib/labels'
import { filterCounts, listedResults, RESULT_FILTERS, resultItems, runningItemIndex, type ListedResult, type ResultItem } from '@/features/runner/lib/results'
import { useElapsed } from '@/features/runner/hooks/use-elapsed'
import { useFollowCurrentLine } from '@/features/runner/hooks/use-follow-current-line'
import { useFollowRunningRow } from '@/features/runner/hooks/use-follow-running-row'
import type { ResultFilter, RunnerSlots } from '@/features/runner/model'
import { useRunnerStore } from '@/features/runner/store'
import { PerformanceResults } from './PerformanceResults'
import { RunLiveSteps, RunSteps } from './RunLiveSteps'
import { RunningRowDetail, RunRowDetail } from './RunRowDetail'
import styles from './RunResults.module.css'

export const RESULT_ROW_HEIGHT = 32
export const ITERATION_HEADING_HEIGHT = 28
/** First estimate of an expanded row before it is measured; the rendered row sets its real height. */
export const EXPANDED_ROW_HEIGHT = 240

const DATE_TIME: Intl.DateTimeFormatOptions = { dateStyle: 'medium', timeStyle: 'medium' }

const NO_MATCHES = <p className={styles.none}>No results match this filter.</p>

interface RunResultsProps {
  itemId: string
  run: Run
  slots: RunnerSlots
}

/** A run's results: summary, Run again and Export, then the rows (functional) or the stats and chart (performance). */
export function RunResults({ itemId, run, slots }: RunResultsProps) {
  const running = useRunnerStore((state) => state.active[itemId] !== undefined)
  const starting = useRunnerStore((state) => state.targets[itemId]?.starting === true)
  const runAgain = useRunnerStore((state) => state.runAgain)
  const exportRun = useRunnerStore((state) => state.exportRun)
  const finished = run.status !== 'running' && run.status !== 'paused'
  const performance = run.config.type === 'performance'

  return (
    <div className={styles.results}>
      {finished ? <Summary run={run} /> : null}
      <div className={styles.actions}>
        <Button variant="secondary" size="sm" disabled={running || starting || !finished} onClick={() => void runAgain(itemId)}>
          Run again
        </Button>
        <Dropdown.Root>
          <Dropdown.Trigger className={styles.export}>Export</Dropdown.Trigger>
          <Dropdown.Menu label="Export run">
            <Dropdown.Item disabled={!finished} onSelect={() => void exportRun(itemId, 'json')}>
              JSON
            </Dropdown.Item>
            {performance ? null : (
              <Dropdown.Item disabled={!finished} onSelect={() => void exportRun(itemId, 'junit')}>
                JUnit XML
              </Dropdown.Item>
            )}
          </Dropdown.Menu>
        </Dropdown.Root>
      </div>
      {run.notices.map((notice) => (
        <Banner.Root key={notice} tone="info">
          <Banner.Message>{notice}</Banner.Message>
        </Banner.Root>
      ))}
      {performance ? run.performance ? <PerformanceResults report={run.performance} /> : null : <RowResults run={run} slots={slots} />}
    </div>
  )
}

interface SummaryProps {
  run: Run
}

function Summary({ run }: SummaryProps) {
  const { summary } = run
  const started = run.startedAt ? formatDateTime(new Date(run.startedAt), DATE_TIME) : '—'
  return (
    <dl className={styles.summary} aria-label="Run summary">
      <div>
        <dt>Status</dt>
        <dd className={styles.status} data-status={run.status}>
          {STATUS_LABELS[run.status]}
        </dd>
      </div>
      <div>
        <dt>Started</dt>
        <dd>{started}</dd>
      </div>
      <div>
        <dt>Duration</dt>
        <dd>{formatDuration(summary.durationMs)}</dd>
      </div>
      <div>
        <dt>Iterations</dt>
        <dd>{summary.iterations}</dd>
      </div>
      <div>
        <dt>Requests</dt>
        <dd>{summary.totalRequests}</dd>
      </div>
      <div>
        <dt>Tests</dt>
        <dd>
          <span className={styles.passed}>{summary.testsPassed} passed</span> · <span className={styles.failed}>{summary.testsFailed} failed</span> ·{' '}
          {summary.testsSkipped} skipped
        </dd>
      </div>
      <div>
        <dt>Avg. response</dt>
        <dd>{formatDuration(summary.avgResponseMs)}</dd>
      </div>
    </dl>
  )
}

interface RowResultsProps {
  run: Run
  slots: RunnerSlots
}

function RowResults({ run, slots }: RowResultsProps) {
  const [filter, setFilter] = useState<ResultFilter>('all')
  const [expanded, setExpanded] = useState<ReadonlySet<number>>(() => new Set())
  const [openIndex, setOpenIndex] = useState<number | null>(null)
  const results = useMemo(() => listedResults(run), [run])
  const counts = useMemo(() => filterCounts(results), [results])
  const items = useMemo(() => resultItems(results, filter), [results, filter])
  const runningIndex = runningItemIndex(items)
  const opened = openIndex === null ? null : (results.find((result) => result.index === openIndex) ?? null)
  const scrollRef = useRef<HTMLDivElement>(null)
  // eslint-disable-next-line react-hooks/incompatible-library -- the virtualizer is read during render only, never memoized
  const virtualizer = useVirtualizer({
    count: items.length,
    getScrollElement: () => scrollRef.current,
    estimateSize: (index) => itemHeight(items[index], expanded),
    getItemKey: (index) => items[index]?.key ?? index,
    overscan: 10,
  })
  const scrollToIndex = useCallback((index: number) => virtualizer.scrollToIndex(index, { align: 'auto' }), [virtualizer])
  const isInView = useCallback((index: number) => virtualizer.getVirtualItems().some((virtual) => virtual.index === index && isVisible(virtual, scrollRef.current)), [virtualizer])
  const onScroll = useFollowRunningRow(runningIndex, { scrollToIndex, isInView })

  function toggle(index: number) {
    setExpanded((current) => {
      const next = new Set(current)
      if (!next.delete(index)) {
        next.add(index)
      }
      return next
    })
  }

  return (
    <div className={cn(styles.rows, opened && styles.withDetail)}>
      <div className={styles.list}>
        <div role="group" aria-label="Filter results" className={styles.filters}>
          {RESULT_FILTERS.map((option) => (
            <button key={option.filter} type="button" aria-pressed={filter === option.filter} className={styles.chip} onClick={() => setFilter(option.filter)}>
              {option.label} <span className={styles.count}>{counts[option.filter]}</span>
            </button>
          ))}
        </div>
        {items.length === 0 ? (
          NO_MATCHES
        ) : (
          <div ref={scrollRef} className={styles.scroll} onScroll={onScroll}>
            <div role="list" aria-label="Run results" className={styles.virtual} style={{ height: virtualizer.getTotalSize() }}>
              {virtualizer.getVirtualItems().map((virtual) => {
                const item = items[virtual.index]
                return item ? (
                  <div
                    key={item.key}
                    ref={virtualizer.measureElement}
                    data-index={virtual.index}
                    role="listitem"
                    className={styles.slot}
                    style={{ transform: `translateY(${virtual.start}px)` }}
                  >
                    {item.kind === 'iteration' ? (
                      <p className={styles.iteration}>
                        Iteration {item.iteration + 1} <span className={styles.count}>{item.count}</span>
                      </p>
                    ) : item.result.row ? (
                      <ResultRow
                        row={item.result.row}
                        expanded={expanded.has(item.result.index)}
                        selected={openIndex === item.result.index}
                        tests={slots.tests}
                        onToggle={() => toggle(item.result.index)}
                        onOpen={() => setOpenIndex(item.result.index)}
                      />
                    ) : (
                      <ListedRow
                        result={item.result}
                        live={item.result.state === 'running' ? run.progress.live : null}
                        rowStartedAt={run.progress.rowStartedAt}
                        expanded={expanded.has(item.result.index)}
                        selected={openIndex !== null && openIndex === item.result.index}
                        onToggle={() => toggle(item.result.index)}
                        onOpen={() => setOpenIndex(item.result.index)}
                      />
                    )}
                  </div>
                ) : null
              })}
            </div>
          </div>
        )}
      </div>
      {opened?.row ? <RunRowDetail key={opened.index} runId={run.id} row={opened.row} response={slots.response} onClose={() => setOpenIndex(null)} /> : null}
      {opened && !opened.row ? <RunningRowDetail key={opened.index} name={displayName(opened)} method={opened.method} onClose={() => setOpenIndex(null)} /> : null}
    </div>
  )
}

function isVisible(virtual: { start: number; end: number }, scroller: HTMLElement | null): boolean {
  if (!scroller) {
    return true
  }
  return virtual.end > scroller.scrollTop && virtual.start < scroller.scrollTop + scroller.clientHeight
}

function itemHeight(item: ResultItem | undefined, expanded: ReadonlySet<number>): number {
  if (item?.kind === 'iteration') {
    return ITERATION_HEADING_HEIGHT
  }
  return item && item.result.index >= 0 && expanded.has(item.result.index) ? EXPANDED_ROW_HEIGHT : RESULT_ROW_HEIGHT
}

function displayName(result: { name: string; aliasName: string }): string {
  return result.aliasName ? `${result.name} · ${result.aliasName}` : result.name
}

const CHEVRON = (
  <svg viewBox="0 0 16 16" aria-hidden="true" className={styles.chevronIcon}>
    <path d="M6 4l4 4-4 4" />
  </svg>
)

interface ListedRowProps {
  result: ListedResult
  live: RunRowLive | null
  rowStartedAt: string
  expanded: boolean
  selected: boolean
  onToggle: () => void
  onOpen: () => void
}

/** A planned row with no result yet: pending, running (expandable, with its live steps) or not run. */
function ListedRow({ result, live, rowStartedAt, expanded, selected, onToggle, onOpen }: ListedRowProps) {
  const name = displayName(result)
  const running = result.state === 'running'
  const state = result.state === 'executed' ? 'pending' : result.state
  return (
    <div className={cn(styles.row, selected && styles.selected)} data-state={state}>
      <div className={styles.line}>
        {running ? (
          <button type="button" aria-expanded={expanded} aria-label={`Details of ${name}`} className={cn(styles.chevron, expanded && styles.open)} onClick={onToggle}>
            {CHEVRON}
          </button>
        ) : (
          <span className={styles.chevronSpace} aria-hidden="true" />
        )}
        <span role="img" aria-label={STATE_LABELS[state]} className={styles.state} data-state={state} />
        <MethodBadge method={result.method} className={styles.method} />
        {running ? (
          <button type="button" className={styles.name} onClick={onOpen} translate="no">
            {name}
          </button>
        ) : (
          <span className={styles.listedName} translate="no">
            {name}
          </span>
        )}
        <span className={styles.stateText}>{STATE_LABELS[state]}</span>
        <span className={styles.metric}>—</span>
        <span className={styles.metric}>{running ? <Elapsed startedAt={rowStartedAt} /> : '—'}</span>
        <span className={styles.metric}>—</span>
      </div>
      {running && expanded ? <RunningExpansion name={name} live={live} /> : null}
    </div>
  )
}

/** The expanded area of the running row; it keeps the executing line in view. */
function RunningExpansion({ name, live }: { name: string; live: RunRowLive | null }) {
  const { areaRef, sync } = useFollowCurrentLine(live)
  return (
    <div ref={areaRef} role="group" aria-label={`Details of ${name}`} tabIndex={0} className={styles.expansion} onScroll={sync}>
      {live ? <RunLiveSteps live={live} onFold={sync} /> : <p className={styles.none}>Running…</p>}
    </div>
  )
}

function Elapsed({ startedAt }: { startedAt: string }) {
  return <>{formatDuration(useElapsed(startedAt))}</>
}

interface ResultRowProps {
  row: RunRowResult
  expanded: boolean
  selected: boolean
  tests: RunnerSlots['tests']
  onToggle: () => void
  onOpen: () => void
}

function ResultRow({ row, expanded, selected, tests, onToggle, onOpen }: ResultRowProps) {
  const name = displayName(row)
  return (
    <div className={cn(styles.row, selected && styles.selected)}>
      <div className={styles.line}>
        <button type="button" aria-expanded={expanded} aria-label={`Details of ${name}`} className={cn(styles.chevron, expanded && styles.open)} onClick={onToggle}>
          {CHEVRON}
        </button>
        <span role="img" aria-label={OUTCOME_LABELS[row.outcome]} className={styles.outcome} data-outcome={row.outcome} />
        <MethodBadge method={row.method} className={styles.method} />
        <button type="button" className={styles.name} onClick={onOpen} translate="no">
          {name}
        </button>
        <span className={styles.url} translate="no">
          {row.url}
        </span>
        <span className={styles.metric}>{row.status > 0 ? row.status : '—'}</span>
        <span className={styles.metric}>{formatDuration(row.durationMs)}</span>
        <span className={styles.metric}>{formatBytes(row.sizeBytes)}</span>
      </div>
      {expanded ? (
        <div role="group" aria-label={`Details of ${name}`} tabIndex={0} className={styles.expansion}>
          {row.steps.length > 0 ? <RunSteps steps={row.steps} checks={false} /> : null}
          {row.error ? (
            <p role="alert" className={styles.rowError}>
              {row.error}
            </p>
          ) : null}
          {tests(row.tests, row.testSummary)}
          {row.scriptErrors.length > 0 ? (
            <ul className={styles.scriptErrors} aria-label="Script errors">
              {row.scriptErrors.map((failure, index) => (
                <li key={index}>
                  {failure.scriptLabel ? `${failure.scriptLabel}: ` : ''}
                  {failure.message}
                </li>
              ))}
            </ul>
          ) : null}
          {row.console.length > 0 ? (
            <ul className={styles.console} aria-label="Console">
              {row.console.map((entry) => (
                <li key={entry.id} data-level={entry.level} translate="no">
                  {entry.summary}
                </li>
              ))}
            </ul>
          ) : null}
        </div>
      ) : null}
    </div>
  )
}
