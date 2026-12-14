import { renderHook } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { useFollowRunningRow } from './use-follow-running-row'

describe('useFollowRunningRow', () => {
  it('follows the running row until the user scrolls it out of view, and again once it is back in view', () => {
    const scrollToIndex = vi.fn()
    let visible = true
    const isInView = () => visible
    const { result, rerender } = renderHook(({ index }) => useFollowRunningRow(index, { scrollToIndex, isInView }), { initialProps: { index: 1 } })
    expect(scrollToIndex).toHaveBeenLastCalledWith(1)
    result.current()
    visible = false
    result.current()
    rerender({ index: 2 })
    expect(scrollToIndex).toHaveBeenCalledTimes(1)
    visible = true
    result.current()
    rerender({ index: 3 })
    expect(scrollToIndex).toHaveBeenLastCalledWith(3)
  })
})
