export interface TextRange {
  from: number
  to: number
}

const OPEN = '{{'
const REFERENCE = /\{\{[^{}]*?\}\}/g
const BRACES = /[{}]/

function references(text: string): TextRange[] {
  return [...text.matchAll(REFERENCE)].map((match) => ({ from: match.index, to: match.index + match[0].length }))
}

/** The `{{name` being typed at the cursor (no braces after it), unless it is already part of a complete reference. */
function openReference(text: string, cursor: number, complete: readonly TextRange[]): TextRange | null {
  const open = text.slice(0, cursor).lastIndexOf(OPEN)
  if (open < 0 || BRACES.test(text.slice(open + OPEN.length, cursor))) {
    return null
  }
  return complete.some((range) => open >= range.from && open < range.to) ? null : { from: open, to: cursor }
}

/**
 * The parts of a secret field shown as `•`: everything but complete `{{…}}` references and the reference being typed
 * at the cursor, so variables stay readable while literal secret text never is. Offsets are UTF-16 units.
 */
export function maskedRanges(text: string, cursor: number): TextRange[] {
  const complete = references(text)
  const open = openReference(text, cursor, complete)
  const shown = open === null ? complete : [...complete, open].sort((left, right) => left.from - right.from)
  const masked: TextRange[] = []
  let position = 0
  for (const range of shown) {
    if (range.from > position) {
      masked.push({ from: position, to: range.from })
    }
    position = Math.max(position, range.to)
  }
  if (position < text.length) {
    masked.push({ from: position, to: text.length })
  }
  return masked
}
