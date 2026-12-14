import { useCallback, useEffect, useRef } from 'react'

interface Follows {
  /** Scrolls the list so that the item at index is in view. */
  scrollToIndex: (index: number) => void
  /** Whether the item at index is in view now. */
  isInView: (index: number) => boolean
}

/** FR-008: keeps the running row in view until the user scrolls it out of view, and follows again once it is back. */
export function useFollowRunningRow(runningIndex: number, { scrollToIndex, isInView }: Follows): () => void {
  const following = useRef(true)
  const programmatic = useRef(false)

  useEffect(() => {
    if (runningIndex < 0 || !following.current) {
      return
    }
    programmatic.current = true
    scrollToIndex(runningIndex)
  }, [runningIndex, scrollToIndex])

  return useCallback(() => {
    if (programmatic.current) {
      programmatic.current = false
      return
    }
    if (runningIndex >= 0) {
      following.current = isInView(runningIndex)
    }
  }, [runningIndex, isInView])
}
