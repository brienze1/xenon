import type { ConsoleEntry } from '@/platform/mappers/console'
import styles from './RunConsole.module.css'

/** The console lines of a row. A request is red only when no response came back: a test may expect a 4xx. */
export function RunConsole({ entries }: { entries: readonly ConsoleEntry[] }) {
  return (
    <ul className={styles.console} aria-label="Console">
      {entries.map((entry) => (
        <li key={entry.id} data-level={lineLevel(entry)} translate="no">
          {entry.summary}
          {entry.kind === 'request' && entry.response && entry.response.statusCode > 0 ? ` ${entry.response.statusCode}` : null}
        </li>
      ))}
    </ul>
  )
}

function lineLevel({ kind, level, response }: ConsoleEntry): ConsoleEntry['level'] {
  if (kind !== 'request') {
    return level
  }
  return response && (response.error !== null || response.statusCode === 0) ? 'error' : 'info'
}
