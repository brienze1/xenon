import { act, renderHook } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { useElapsed } from './use-elapsed'

describe('useElapsed', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-12-14T10:00:05.000Z'))
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  it('ticks every second from the start, and is 0 without one', () => {
    const { result, rerender } = renderHook(({ startedAt }) => useElapsed(startedAt), { initialProps: { startedAt: '2026-12-14T10:00:00.000Z' } })
    expect(result.current).toBe(5000)
    act(() => {
      vi.advanceTimersByTime(2000)
    })
    expect(result.current).toBe(7000)
    rerender({ startedAt: '' })
    expect(result.current).toBe(0)
  })
})
