import { fireEvent, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useFollowCurrentLine } from './use-follow-current-line'

const AREA_TOP = 100
const AREA_HEIGHT = 300
const LINE_HEIGHT = 20

function Area({ update, line }: { update: object; line: number | null }) {
  const { areaRef, sync } = useFollowCurrentLine(update)
  return (
    <div data-testid="ancestor">
      <div ref={areaRef} data-testid="area" onScroll={sync}>
        {line === null ? null : <p data-current="true" data-line={line} />}
      </div>
    </div>
  )
}

describe('useFollowCurrentLine', () => {
  beforeEach(() => {
    vi.spyOn(Element.prototype, 'clientHeight', 'get').mockReturnValue(AREA_HEIGHT)
    vi.spyOn(Element.prototype, 'getBoundingClientRect').mockImplementation(function (this: Element) {
      const line = this.getAttribute('data-line')
      if (line === null) {
        return new DOMRect(0, AREA_TOP, 100, AREA_HEIGHT)
      }
      return new DOMRect(0, AREA_TOP + Number(line) * LINE_HEIGHT - (this.parentElement?.scrollTop ?? 0), 100, LINE_HEIGHT)
    })
  })

  const area = () => screen.getByTestId('area')
  function scrollTo(top: number) {
    area().scrollTop = top
    fireEvent.scroll(area())
  }

  it('scrolls the area by the least amount that shows the line, and never its ancestors', () => {
    const { rerender } = render(<Area update={{}} line={5} />)
    expect(area().scrollTop).toBe(0)
    rerender(<Area update={{}} line={30} />)
    expect(area().scrollTop).toBe(31 * LINE_HEIGHT - AREA_HEIGHT)
    rerender(<Area update={{}} line={2} />)
    expect(area().scrollTop).toBe(2 * LINE_HEIGHT)
    expect(screen.getByTestId('ancestor').scrollTop).toBe(0)
  })

  it('stops while the user has the line scrolled out of view, and follows again once it is back', () => {
    const { rerender } = render(<Area update={{}} line={30} />)
    scrollTo(0)
    rerender(<Area update={{}} line={31} />)
    expect(area().scrollTop).toBe(0)
    scrollTo(31 * LINE_HEIGHT - 100)
    rerender(<Area update={{}} line={50} />)
    expect(area().scrollTop).toBe(51 * LINE_HEIGHT - AREA_HEIGHT)
  })

  it('does not move, and keeps following, while there is no current line', () => {
    const { rerender } = render(<Area update={{}} line={30} />)
    const before = area().scrollTop
    rerender(<Area update={{}} line={null} />)
    fireEvent.scroll(area())
    expect(area().scrollTop).toBe(before)
    rerender(<Area update={{}} line={40} />)
    expect(area().scrollTop).toBe(41 * LINE_HEIGHT - AREA_HEIGHT)
  })
})
