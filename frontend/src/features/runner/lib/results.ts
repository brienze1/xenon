import type { Run, RunRowResult, RunRowState, RunStatus } from '@/platform/mappers/runner'
import type { ResultFilter } from '@/features/runner/model'

export const RESULT_FILTERS: ReadonlyArray<{ filter: ResultFilter; label: string }> = [
  { filter: 'all', label: 'All' },
  { filter: 'passed', label: 'Passed' },
  { filter: 'failed', label: 'Failed' },
  { filter: 'skipped', label: 'Skipped' },
  { filter: 'pending', label: 'Pending' },
]

/** A run still running or paused: it is not stored yet, so it cannot be deleted. */
export function isRunInProgress(run: { status: RunStatus }): boolean {
  return run.status === 'running' || run.status === 'paused'
}

/** One listed row: an executed row carries its result; a pending, running or not run one only its planned identity. */
export interface ListedResult {
  iteration: number
  position: number
  state: RunRowState
  name: string
  method: string
  aliasName: string
  /** The result of an executed row; null otherwise. */
  row: RunRowResult | null
  /** The index the row has (executed) or will have once recorded (running); -1 for pending and not run rows. */
  index: number
}

/** Every listed row of a run: its listing, or its executed rows for a run without planned rows. */
export function listedResults(run: Run): ListedResult[] {
  if (run.listing.length === 0) {
    return run.rows.map((row) => ({ iteration: row.iteration, position: row.position, state: 'executed', name: row.name, method: row.method, aliasName: row.aliasName, row, index: row.index }))
  }
  return run.listing.map((listed) => {
    const row = listed.state === 'executed' ? (run.rows[listed.resultIndex] ?? null) : null
    const index = row ? row.index : listed.state === 'running' ? run.rows.length : -1
    return { iteration: listed.iteration, position: listed.position, state: listed.state, name: listed.name, method: listed.method, aliasName: listed.aliasName, row, index }
  })
}

/** FR-025: All is every listed row; Passed/Failed/Skipped are executed rows by outcome (Failed covers errors and cancelled rows); Pending is the running and pending rows. */
export function matchesFilter(result: ListedResult, filter: ResultFilter): boolean {
  const outcome = result.row?.outcome
  switch (filter) {
    case 'all':
      return true
    case 'passed':
      return outcome === 'passed'
    case 'failed':
      return outcome === 'failed' || outcome === 'error' || outcome === 'cancelled'
    case 'skipped':
      return outcome === 'skipped'
    case 'pending':
      return result.state === 'running' || result.state === 'pending'
  }
}

export function filterCounts(results: readonly ListedResult[]): Record<ResultFilter, number> {
  const counts: Record<ResultFilter, number> = { all: results.length, passed: 0, failed: 0, skipped: 0, pending: 0 }
  for (const result of results) {
    for (const filter of ['passed', 'failed', 'skipped', 'pending'] as const) {
      if (matchesFilter(result, filter)) {
        counts[filter]++
      }
    }
  }
  return counts
}

/** One line of the virtualized results list: an iteration heading or a listed row. */
export type ResultItem = { kind: 'iteration'; key: string; iteration: number; count: number } | { kind: 'row'; key: string; result: ListedResult }

/** The filtered listed rows grouped by iteration, flattened for the virtualized list. */
export function resultItems(results: readonly ListedResult[], filter: ResultFilter): ResultItem[] {
  const items: ResultItem[] = []
  const seen = new Map<string, number>()
  let heading: Extract<ResultItem, { kind: 'iteration' }> | null = null
  for (const result of results) {
    if (!matchesFilter(result, filter)) {
      continue
    }
    if (heading === null || heading.iteration !== result.iteration) {
      heading = { kind: 'iteration', key: `iteration-${result.iteration}`, iteration: result.iteration, count: 0 }
      items.push(heading)
    }
    heading.count++
    const identity = `row-${result.iteration}-${result.position}-${result.state}-${result.index}`
    const repeat = seen.get(identity) ?? 0
    seen.set(identity, repeat + 1)
    items.push({ kind: 'row', key: repeat === 0 ? identity : `${identity}-${repeat}`, result })
  }
  return items
}

/** The position of the running row among the items, or -1. */
export function runningItemIndex(items: readonly ResultItem[]): number {
  return items.findIndex((item) => item.kind === 'row' && item.result.state === 'running')
}
