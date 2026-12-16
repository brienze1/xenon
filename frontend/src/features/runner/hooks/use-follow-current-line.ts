import { useCallback, useLayoutEffect, useRef, type RefObject } from 'react'

const ROUNDING = 1

interface FollowCurrentLine {
  areaRef: RefObject<HTMLDivElement | null>
  /** Call when the area scrolls or its content changes size: follows only while the current line is in view. */
  sync: () => void
}

/**
 * FR-006 and FR-007 of XEN-027: on every update, scrolls the area (never its ancestors) so that its element marked
 * data-current is in view, until the user moves that element out of view.
 */
export function useFollowCurrentLine(update: unknown): FollowCurrentLine {
  const areaRef = useRef<HTMLDivElement>(null)
  const following = useRef(true)

  useLayoutEffect(() => {
    if (areaRef.current && following.current) {
      areaRef.current.scrollTop += distanceToView(areaRef.current)
    }
  }, [update])

  const sync = useCallback(() => {
    if (areaRef.current) {
      following.current = Math.abs(distanceToView(areaRef.current)) <= ROUNDING
    }
  }, [])

  return { areaRef, sync }
}

/** How far the area must scroll to show its current line whole: 0 when it does, or when there is no such line. */
function distanceToView(area: HTMLElement): number {
  const line = area.querySelector('[data-current]')?.getBoundingClientRect()
  if (!line) {
    return 0
  }
  const top = area.getBoundingClientRect().top + area.clientTop
  const bottom = top + area.clientHeight
  if (line.top < top) {
    return line.top - top
  }
  return Math.max(0, line.bottom - bottom)
}
