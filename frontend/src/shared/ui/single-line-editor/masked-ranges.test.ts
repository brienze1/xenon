import { describe, expect, it } from 'vitest'
import { maskedRanges } from './masked-ranges'

describe('maskedRanges', () => {
  it.each([
    ['literals around a complete reference', 'pa55{{suffix}}', 14, [{ from: 0, to: 4 }]],
    ['an open reference ending at the cursor', 'pa55{{su', 8, [{ from: 0, to: 4 }]],
    ['an open reference away from the cursor', 'pa55{{su', 2, [{ from: 0, to: 8 }]],
    ['text after the cursor past an open reference', 'pa55{{su', 7, [{ from: 0, to: 4 }, { from: 7, to: 8 }]],
    ['a literal between two references', '{{a}}x{{b}}', 0, [{ from: 5, to: 6 }]],
    ['an empty text', '', 0, []],
    ['only literals', 'secret', 3, [{ from: 0, to: 6 }]],
    ['a brace after the opening braces', '{{a{b', 5, [{ from: 0, to: 5 }]],
    ['an empty reference', 'x{{}}', 5, [{ from: 0, to: 1 }]],
    ['an emoji counted in UTF-16 units', '😀{{k}}', 7, [{ from: 0, to: 2 }]],
  ])('masks %s', (_case, text, cursor, expected) => {
    expect(maskedRanges(text, cursor)).toEqual(expected)
  })
})
