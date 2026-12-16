import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterAll, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest'
import type { SendResult } from '@/platform/mappers/request'
import type { RunnerSlots } from '@/features/runner/model'
import { injectStylesheets } from '@/test/stylesheets'

vi.mock('@/platform/services/runner', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/platform/services/runner')>()),
  startRun: vi.fn(),
  getRun: vi.fn(),
  exportRun: vi.fn(),
  runResponse: vi.fn(),
}))
vi.mock('@/platform/services/dialogs', () => ({ pickFile: vi.fn(), pickSaveFile: vi.fn(), pickFolder: vi.fn() }))
vi.mock('@/platform/services/workspaces', () => ({ listWorkspaces: vi.fn(), createWorkspace: vi.fn(), activateWorkspace: vi.fn() }))

const service = await import('@/platform/services/runner')
const dialogs = await import('@/platform/services/dialogs')
const { useWorkspacesStore } = await import('@/features/workspaces/store')
const { useResponseViewerStore } = await import('@/features/response-viewer/store')
const { useRunnerStore } = await import('@/features/runner/store')
const { readyTarget, run, runConfig, runPlan, runRow, runSummaryView } = await import('@/features/runner/test-fixtures')
const { RunResults } = await import('./RunResults')

const slots: RunnerSlots = {
  response: (key, result: SendResult) => (
    <p>
      Response {key} {result.statusCode}
    </p>
  ),
}

const offsetHeight = Object.getOwnPropertyDescriptor(HTMLElement.prototype, 'offsetHeight')

beforeAll(() => {
  Object.defineProperty(HTMLElement.prototype, 'offsetHeight', { configurable: true, get: () => 600 })
})

afterAll(() => {
  if (offsetHeight) {
    Object.defineProperty(HTMLElement.prototype, 'offsetHeight', offsetHeight)
  }
})

function seed(shown = run()) {
  useRunnerStore.setState({ targets: { c1: readyTarget(runPlan(), { view: 'results', runId: shown.id, run: shown }) } })
  return shown
}

function results() {
  return screen.getByRole('list', { name: 'Run results' })
}

function stepLines() {
  return [...screen.getByRole('list', { name: 'Steps' }).querySelectorAll('p, li li')].map((line) => line.textContent)
}

function requestEntry(id: string, statusCode: number | null, error: string | null = null) {
  const response = { statusCode: statusCode ?? 0, statusText: '', timeMs: 1, sizeBytes: 0, error, headers: null, body: null, bodyUrl: null, contentType: '', isBinary: false }
  return { ...consoleEntry(id, `GET /${id}`), kind: 'request' as const, level: 'error' as const, response: statusCode === null ? null : response }
}

function consoleEntry(id: string, summary: string) {
  return {
    id,
    sendId: 's',
    kind: 'log' as const,
    level: 'log' as const,
    summary,
    createdAt: '',
    arguments: [],
    masked: false,
    scriptLabel: null,
    line: null,
    column: null,
    request: null,
    response: null,
    values: null,
  }
}

describe('RunResults', () => {
  beforeEach(() => {
    vi.resetAllMocks()
    useRunnerStore.getState().reset()
    useResponseViewerStore.getState().reset()
    useWorkspacesStore.setState({ activeLocalId: 'L1' })
  })

  it('shows the summary of a finished run', () => {
    const shown = seed()
    render(<RunResults itemId="c1" run={shown} slots={slots} />)
    const summary = screen.getByLabelText('Run summary')
    const text = summary.textContent
    expect(text).toContain('Completed')
    expect(text).toContain('Iterations1')
    expect(text).toContain('Requests2')
    expect(text).toContain('3 passed · 1 failed · 0 skipped')
    expect(text).toContain('120')
  })

  it('groups rows by iteration and filters them per FR-034', async () => {
    const shown = seed(
      run({
        rows: [
          runRow(0, { name: 'Login', outcome: 'passed' }),
          runRow(1, { name: 'Get order', outcome: 'failed' }),
          runRow(2, { name: 'Login', iteration: 1, outcome: 'skipped' }),
          runRow(3, { name: 'Get order', iteration: 1, outcome: 'cancelled' }),
        ],
      }),
    )
    render(<RunResults itemId="c1" run={shown} slots={slots} />)
    const lines = within(results())
      .getAllByRole('listitem')
      .map((item) => (item.querySelector('p') ? item.textContent : within(item).getAllByRole('button')[1]!.textContent))
    expect(lines).toEqual(['Iteration 1 2', 'Login', 'Get order', 'Iteration 2 2', 'Login', 'Get order'])
    const filters = screen.getByRole('group', { name: 'Filter results' })
    expect(within(filters).getAllByRole('button').map((chip) => chip.textContent)).toEqual(['All 4', 'Passed 1', 'Failed 2', 'Skipped 1', 'Pending 0'])
    await userEvent.click(within(filters).getByRole('button', { name: 'Failed 2' }))
    expect(within(filters).getByRole('button', { name: 'Failed 2' })).toHaveAttribute('aria-pressed', 'true')
    expect(within(results()).getAllByRole('img').map((icon) => icon.getAttribute('aria-label'))).toEqual(['Failed', 'Cancelled'])
    await userEvent.click(within(filters).getByRole('button', { name: 'Skipped 1' }))
    expect(within(results()).getAllByRole('img').map((icon) => icon.getAttribute('aria-label'))).toEqual(['Skipped'])
  })

  it('shows a row’s alias, URL, status, time and size, and expands it to its tests, script errors and console', async () => {
    const shown = seed(
      run({
        rows: [
          runRow(0, {
            name: 'Login',
            aliasName: 'mx-test-user',
            url: 'https://api.test/login',
            status: 201,
            tests: [{ index: 0, name: 'is created', status: 'passed', errorMessage: '', scriptLabel: 'Login · Post-response', async: false }],
            scriptErrors: [{ kind: 'error', message: 'boom', line: null, column: null, scriptLabel: 'Login · Post-response' }],
            console: [
              {
                id: 'k1',
                sendId: 's',
                kind: 'log',
                level: 'log',
                summary: 'hello from the script',
                createdAt: '',
                arguments: [],
                masked: false,
                scriptLabel: null,
                line: null,
                column: null,
                request: null,
                response: null,
                values: null,
              },
            ],
          }),
        ],
      }),
    )
    render(<RunResults itemId="c1" run={shown} slots={slots} />)
    const row = within(results()).getAllByRole('listitem')[1]!
    expect(row).toHaveTextContent('Login · mx-test-user')
    expect(row).toHaveTextContent('https://api.test/login')
    expect(row).toHaveTextContent('201')
    const toggle = within(row).getByRole('button', { name: 'Details of Login · mx-test-user' })
    await userEvent.click(toggle)
    expect(toggle).toHaveAttribute('aria-expanded', 'true')
    expect(stepLines()).toEqual(['RequestPassed', 'Login · Post-responseFailed', 'is createdPassed'])
    expect(within(screen.getByRole('list', { name: 'Script errors' })).getByRole('listitem')).toHaveTextContent('Login · Post-response: boom')
    expect(within(screen.getByRole('list', { name: 'Console' })).getByRole('listitem')).toHaveTextContent('hello from the script')
  })

  it('opens a row in a side panel with the request as sent and notes responses that were not persisted', async () => {
    const shown = seed(
      run({
        rows: [
          runRow(0, {
            name: 'Login',
            method: 'POST',
            sentRequest: { method: 'POST', url: 'https://api.test/login', headers: [{ key: 'Authorization', value: '•••••' }], body: '{"user":"luis"}' },
          }),
        ],
      }),
    )
    render(<RunResults itemId="c1" run={shown} slots={slots} />)
    await userEvent.click(within(results()).getByRole('button', { name: 'Login' }))
    const detail = screen.getByRole('complementary', { name: 'Login details' })
    expect(within(detail).getByRole('region', { name: 'Request' })).toHaveTextContent('https://api.test/login')
    expect(within(detail).getByText('Authorization', { selector: 'dt' }).nextElementSibling).toHaveTextContent('•••••')
    expect(within(detail).getByLabelText('Request body')).toHaveTextContent('{"user":"luis"}')
    expect(within(detail).getByText('Responses were not persisted for this run.')).toBeInTheDocument()
    expect(service.runResponse).not.toHaveBeenCalled()
    await userEvent.click(within(detail).getByRole('button', { name: 'Close details' }))
    expect(screen.queryByRole('complementary')).not.toBeInTheDocument()
  })

  it('shows a persisted response through the response viewer, keyed by the run response key', async () => {
    vi.mocked(service.runResponse).mockResolvedValue({ statusCode: 200, bodyUrl: '/body' } as SendResult)
    const shown = seed(run({ rows: [runRow(0, { name: 'Login', responseBodyUrl: '/body/run:R1:0' })] }))
    render(<RunResults itemId="c1" run={shown} slots={slots} />)
    await userEvent.click(within(results()).getByRole('button', { name: 'Login' }))
    expect(await screen.findByText('Response run:R1:0 200')).toBeInTheDocument()
    expect(service.runResponse).toHaveBeenCalledWith('L1', 'R1', 0)
  })

  it('notes a persisted response this session no longer holds', async () => {
    vi.mocked(service.runResponse).mockRejectedValue({ cause: { error: { code: 'RUN-01404', description: 'gone' } } })
    const shown = seed(run({ rows: [runRow(0, { name: 'Login', responseBodyUrl: '/body/run:R1:0' })] }))
    render(<RunResults itemId="c1" run={shown} slots={slots} />)
    await userEvent.click(within(results()).getByRole('button', { name: 'Login' }))
    expect(await screen.findByText('Responses were not persisted for this run.')).toBeInTheDocument()
  })

  it('renders only the visible rows of 10,000 results', () => {
    const rows = Array.from({ length: 10_000 }, (_, index) => runRow(index, { iteration: Math.floor(index / 100) }))
    const shown = seed(run({ rows }))
    render(<RunResults itemId="c1" run={shown} slots={slots} />)
    const mounted = within(results()).getAllByRole('listitem')
    expect(mounted.length).toBeGreaterThan(0)
    expect(mounted.length).toBeLessThan(60)
  })

  it('runs again with the run’s configuration and exports JSON or JUnit XML', async () => {
    const stored = run({ config: runConfig({ environmentId: 'none' }) })
    seed(stored)
    vi.mocked(service.startRun).mockResolvedValue(runSummaryView({ id: 'R2' }))
    vi.mocked(service.getRun).mockResolvedValue(run({ id: 'R2', status: 'running' }))
    vi.mocked(dialogs.pickSaveFile).mockResolvedValue('/out/run.xml')
    render(<RunResults itemId="c1" run={stored} slots={slots} />)
    await userEvent.click(screen.getByRole('button', { name: 'Export' }))
    expect(within(screen.getByRole('menu', { name: 'Export run' })).getAllByRole('menuitem').map((item) => item.textContent)).toEqual(['JSON', 'JUnit XML'])
    await userEvent.click(screen.getByRole('menuitem', { name: 'JUnit XML' }))
    expect(service.exportRun).toHaveBeenCalledWith('L1', 'R1', 'junit', '/out/run.xml')
    await userEvent.click(screen.getByRole('button', { name: 'Run again' }))
    expect(vi.mocked(service.startRun).mock.calls[0]![2]).toEqual(stored.config)
  })

  it('shows the statistics of a performance run and exports it as JSON only', async () => {
    const shown = seed(
      run({
        config: runConfig({ type: 'performance' }),
        rows: [],
        performance: {
          overall: { requestId: '', name: 'All', count: 10, avgMs: 1, p90Ms: 1, p95Ms: 1, p99Ms: 1, minMs: 1, maxMs: 1, throughput: 1, errorRate: 0, statusCounts: [] },
          perRequest: [],
          series: [],
        },
      }),
    )
    render(<RunResults itemId="c1" run={shown} slots={slots} />)
    expect(screen.getByRole('table', { name: 'Performance statistics' })).toBeInTheDocument()
    expect(screen.queryByRole('list', { name: 'Run results' })).not.toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Export' }))
    expect(within(screen.getByRole('menu', { name: 'Export run' })).getAllByRole('menuitem').map((item) => item.textContent)).toEqual(['JSON'])
  })

  it('disables Run again while a run is active on the target', () => {
    const shown = seed()
    useRunnerStore.setState({ active: { c1: runSummaryView({ id: 'R9' }) } })
    render(<RunResults itemId="c1" run={shown} slots={slots} />)
    expect(screen.getByRole('button', { name: 'Run again' })).toBeDisabled()
  })

  it('keeps an answered request neutral with its status, and red the ones with no response', async () => {
    const entries = [requestEntry('taken', 409), requestEntry('down', 0), requestEntry('old', null), { ...consoleEntry('k', 'careful'), level: 'warn' as const }]
    render(<RunResults itemId="c1" run={seed(run({ rows: [runRow(0, { name: 'Login', console: entries })] }))} slots={slots} />)
    await userEvent.click(screen.getByRole('button', { name: 'Details of Login' }))
    const lines = within(screen.getByRole('list', { name: 'Console' })).getAllByRole('listitem')
    expect(lines.map((line) => [line.textContent, line.dataset.level])).toEqual([
      ['GET /taken 409', 'info'],
      ['GET /down', 'error'],
      ['GET /old', 'info'],
      ['careful', 'warn'],
    ])
  })

  it('stacks an expanded row’s parts in normal flow and caps the panel at 320 px', async () => {
    injectStylesheets('src/features/runner/components/RunResults.module.css')
    const shown = seed(
      run({
        rows: [
          runRow(0, {
            name: 'Login',
            error: 'timeout',
            tests: [{ index: 0, name: 'is ok', status: 'passed', errorMessage: '', scriptLabel: '', async: false }],
            scriptErrors: [{ kind: 'error', message: 'boom', line: null, column: null, scriptLabel: 'Login · Post-response' }],
            console: [consoleEntry('k1', 'GET https://api.test/health')],
          }),
        ],
      }),
    )
    render(<RunResults itemId="c1" run={shown} slots={slots} />)
    const toggle = screen.getByRole('button', { name: 'Details of Login' })
    await userEvent.click(toggle)
    const panel = toggle.closest('[role="listitem"]')!.querySelector<HTMLElement>('.expansion')!
    const style = getComputedStyle(panel)
    expect(style.display).toBe('block')
    expect(style.maxHeight).toBe('320px')
    expect(style.overflow).toBe('auto')
    expect(panel.children).toHaveLength(4)
  })

  it('lets the keyboard reach and scroll an expanded row’s details', async () => {
    const shown = seed(run({ rows: [runRow(0, { name: 'Login', aliasName: 'mx-test-user' })] }))
    render(<RunResults itemId="c1" run={shown} slots={slots} />)
    const row = within(results()).getAllByRole('listitem')[1]!
    await userEvent.click(within(row).getByRole('button', { name: 'Details of Login · mx-test-user' }))
    const details = screen.getByRole('group', { name: 'Details of Login · mx-test-user' })
    expect(details).toHaveAttribute('tabindex', '0')
    expect(details).toHaveTextContent('No tests')
    within(row).getByRole('button', { name: 'Login · mx-test-user' }).focus()
    await userEvent.tab()
    expect(details).toHaveFocus()
  })

  it('measures every row instead of giving it a fixed height', async () => {
    injectStylesheets('src/features/runner/components/RunResults.module.css')
    const shown = seed(run({ rows: [runRow(0, { name: 'Login' }), runRow(1, { name: 'Get order' }), runRow(2, { name: 'Login', iteration: 1 })] }))
    render(<RunResults itemId="c1" run={shown} slots={slots} />)
    await userEvent.click(screen.getAllByRole('button', { name: 'Details of Login' })[0]!)
    await userEvent.click(screen.getByRole('button', { name: 'Details of Get order' }))
    const items = [...results().children] as HTMLElement[]
    items.forEach((item, position) => {
      expect(item.dataset.index).toBe(String(position))
      expect(item.style.height).toBe('')
      expect(item.style.transform).toMatch(/^translateY\(/)
    })
    expect(getComputedStyle(items[0]!.querySelector('p')!).height).toBe('28px')
    for (const item of items) {
      const row = item.querySelector('.row')
      if (row) {
        expect(getComputedStyle(row).height).not.toBe('100%')
      }
    }
  })

  it('keeps an expanded row expanded and measured while a live run refreshes', async () => {
    const first = seed(run({ status: 'running', rows: [runRow(0, { name: 'Login', console: [consoleEntry('k1', 'one')] })] }))
    const { rerender } = render(<RunResults itemId="c1" run={first} slots={slots} />)
    await userEvent.click(screen.getByRole('button', { name: 'Details of Login' }))
    const refreshed = run({
      status: 'running',
      rows: [runRow(0, { name: 'Login', console: [consoleEntry('k1', 'one'), consoleEntry('k2', 'two')] }), runRow(1, { name: 'Get order' })],
    })
    rerender(<RunResults itemId="c1" run={refreshed} slots={slots} />)
    const details = screen.getByRole('group', { name: 'Details of Login' })
    expect(within(within(details).getByRole('list', { name: 'Console' })).getAllByRole('listitem')).toHaveLength(2)
    for (const item of Array.from(results().children) as HTMLElement[]) {
      expect(item).toHaveAttribute('data-index')
      expect(item.style.height).toBe('')
    }
  })

  describe('a live run', () => {
    const planned = { number: 1, method: 'GET', aliasName: '', folderPath: [] }
    const listed = (iteration: number, position: number, state: 'executed' | 'running' | 'pending' | 'not_run', resultIndex = -1) => ({ ...planned, name: `R${position}`, iteration, position, state, resultIndex })
    const live = {
      steps: [
        { phase: 'pre_request' as const, ownerKind: 'collection', ownerName: 'Shop', state: 'passed' as const, checks: [] },
        { phase: 'request' as const, ownerKind: '', ownerName: '', state: 'passed' as const, checks: [] },
        {
          phase: 'post_response' as const,
          ownerKind: 'request',
          ownerName: 'R1',
          state: 'running' as const,
          checks: [
            ...['a', 'b', 'c', 'd', 'e'].map((label) => ({ kind: 'test' as const, label, state: 'passed' as const, error: '', expected: true })),
            { kind: 'send_request' as const, label: 'GET https://x/f', state: 'running' as const, error: '', expected: true },
            ...['g', 'h', 'i', 'j'].map((label) => ({ kind: 'test' as const, label, state: 'waiting' as const, error: '', expected: true })),
          ],
        },
      ],
      console: [consoleEntry('c1', 'shop pre')],
      earlierConsole: 2,
    }
    function liveRun() {
      return run({
        status: 'running',
        rows: [runRow(0, { name: 'R0', outcome: 'passed', position: 0 })],
        listing: [listed(0, 0, 'executed', 0), listed(0, 1, 'running'), listed(0, 2, 'pending'), listed(1, 0, 'pending'), listed(1, 1, 'pending'), listed(1, 2, 'pending')],
        progress: { ...run().progress, position: 1, rowStartedAt: new Date(Date.now() - 3000).toISOString(), live },
      })
    }

    it('lists every planned row with its state label, and counts Pending as the running and pending rows', async () => {
      const shown = seed(liveRun())
      render(<RunResults itemId="c1" run={shown} slots={slots} />)
      expect(within(results()).getAllByRole('img').map((icon) => icon.getAttribute('aria-label'))).toEqual(['Passed', 'Running', 'Pending', 'Pending', 'Pending', 'Pending'])
      const filters = screen.getByRole('group', { name: 'Filter results' })
      expect(within(filters).getAllByRole('button').map((chip) => chip.textContent)).toEqual(['All 6', 'Passed 1', 'Failed 0', 'Skipped 0', 'Pending 5'])
      await userEvent.click(within(filters).getByRole('button', { name: 'Pending 5' }))
      expect(within(results()).getAllByRole('img').map((icon) => icon.getAttribute('aria-label'))).toEqual(['Running', 'Pending', 'Pending', 'Pending', 'Pending'])
    })

    it('expands the running row to its live steps, checks and console, without a live region', async () => {
      const shown = seed(liveRun())
      const { container } = render(<RunResults itemId="c1" run={shown} slots={slots} />)
      await userEvent.click(within(results()).getByRole('button', { name: 'Details of R1' }))
      const checks = screen.getByRole('list', { name: 'Checks of R1 · Post-response' })
      const states = within(checks).getAllByRole('img').map((icon) => icon.getAttribute('aria-label'))
      expect(states.filter((state) => state === 'Passed')).toHaveLength(5)
      expect(states.filter((state) => state === 'Running')).toHaveLength(1)
      expect(states.filter((state) => state === 'Waiting')).toHaveLength(4)
      expect(screen.getByText('2 earlier lines')).toBeInTheDocument()
      expect(screen.getByText('shop pre')).toBeInTheDocument()
      expect(container.querySelector('[aria-live]')).toBeNull()
    })

    function withChecks(...states: { step: 'passed' | 'running' | 'not_run'; checks: ('passed' | 'failed' | 'not_run')[] }[]) {
      const shown = liveRun()
      const steps = states.map(({ step, checks }, at) => ({
        phase: 'pre_request' as const,
        ownerKind: 'request',
        ownerName: `S${at}`,
        state: step,
        checks: checks.map((state, index) => ({ kind: 'test' as const, label: `S${at} ${state} ${index}`, state, error: '', expected: true })),
      }))
      return { ...shown, progress: { ...shown.progress, live: { steps, console: [], earlierConsole: 0 } } }
    }

    it('folds a step’s Not run checks into one line after the others, opened per step by keyboard', async () => {
      const shown = seed(withChecks({ step: 'passed', checks: ['not_run', 'passed', 'not_run', 'failed', 'not_run'] }, { step: 'not_run', checks: ['not_run'] }, { step: 'running', checks: ['passed'] }))
      render(<RunResults itemId="c1" run={shown} slots={slots} />)
      await userEvent.click(within(results()).getByRole('button', { name: 'Details of R1' }))
      const first = within(screen.getByRole('list', { name: 'Checks of S0 · Pre-request' }))
      expect(first.getAllByRole('listitem').map((item) => item.textContent)).toEqual(['S0 passed 1Passed', 'S0 failed 3Failed', '3 not run'])
      const fold = first.getByRole('button', { name: '3 not run' })
      expect(fold).toHaveAttribute('aria-expanded', 'false')
      fold.focus()
      await userEvent.keyboard('{Enter}')
      expect(fold).toHaveAttribute('aria-expanded', 'true')
      expect(within(first.getByRole('list', { name: 'Not run checks of S0 · Pre-request' })).getAllByRole('listitem').map((item) => item.textContent)).toEqual(['S0 not_run 0Not run', 'S0 not_run 2Not run', 'S0 not_run 4Not run'])
      expect(screen.getByRole('button', { name: '1 not run' })).toHaveAttribute('aria-expanded', 'false')
      expect(within(screen.getByRole('list', { name: 'Checks of S2 · Pre-request' })).queryByRole('button')).toBeNull()
      await userEvent.keyboard('{Enter}')
      expect(screen.queryByText('S0 not_run 0')).toBeNull()
    })

    it('marks the line the expanded area follows', async () => {
      const { container } = render(<RunResults itemId="c1" run={seed(liveRun())} slots={slots} />)
      await userEvent.click(within(results()).getByRole('button', { name: 'Details of R1' }))
      const current = container.querySelectorAll('[data-current]')
      expect(current).toHaveLength(1)
      expect(current[0]).toHaveTextContent('GET https://x/f')
    })

    it('opens the running row’s detail as Running…', async () => {
      const shown = seed(liveRun())
      render(<RunResults itemId="c1" run={shown} slots={slots} />)
      await userEvent.click(within(results()).getByRole('button', { name: 'R1' }))
      expect(within(screen.getByRole('complementary', { name: 'R1 details' })).getByRole('status')).toHaveTextContent('Running…')
    })

    it('shows a request of the running row in red only when no response came back', async () => {
      const shown = liveRun()
      const live = { ...shown.progress.live!, console: [requestEntry('taken', 409), requestEntry('down', 0, 'refused')] }
      render(<RunResults itemId="c1" run={seed({ ...shown, progress: { ...shown.progress, live } })} slots={slots} />)
      await userEvent.click(within(results()).getByRole('button', { name: 'Details of R1' }))
      const lines = within(screen.getByRole('list', { name: 'Console' })).getAllByRole('listitem')
      expect(lines.map((line) => [line.textContent, line.dataset.level])).toEqual([
        ['GET /taken 409', 'info'],
        ['GET /down', 'error'],
      ])
    })

    it('shows a stopped run’s rows that never ran as Not run, and the stopped row’s steps', async () => {
      const stopped = run({
        status: 'stopped',
        rows: [runRow(0, { name: 'R0', outcome: 'cancelled', steps: [{ phase: 'request', ownerKind: '', ownerName: '', state: 'stopped', checks: [] }] })],
        listing: [listed(0, 0, 'executed', 0), listed(0, 1, 'not_run'), listed(0, 2, 'not_run')],
      })
      render(<RunResults itemId="c1" run={seed(stopped)} slots={slots} />)
      expect(within(results()).getAllByRole('img').map((icon) => icon.getAttribute('aria-label'))).toEqual(['Cancelled', 'Not run', 'Not run'])
      await userEvent.click(within(screen.getByRole('group', { name: 'Filter results' })).getByRole('button', { name: 'Pending 0' }))
      expect(screen.getByText('No results match this filter.')).toBeInTheDocument()
      await userEvent.click(within(screen.getByRole('group', { name: 'Filter results' })).getByRole('button', { name: 'All 3' }))
      await userEvent.click(within(results()).getByRole('button', { name: 'Details of R0' }))
      expect(within(screen.getByRole('list', { name: 'Steps' })).getByText('Stopped here')).toBeInTheDocument()
    })

    it('renders only the visible window of a 10,000-row listing', () => {
      const listing = Array.from({ length: 10000 }, (_, index) => listed(Math.floor(index / 100), index % 100, 'pending'))
      render(<RunResults itemId="c1" run={seed(run({ status: 'running', rows: [], listing }))} slots={slots} />)
      expect(within(results()).getAllByRole('listitem').length).toBeLessThan(100)
    })
  })
})
