import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { emptyAuth, type RequestAuth } from '@/platform/mappers/request'
import type { ItemSettings } from '@/platform/mappers/tree'

vi.mock('@/platform/services/oauth', () => ({
  getNewToken: vi.fn(),
  refreshToken: vi.fn(),
  getToken: vi.fn(),
  revealToken: vi.fn(),
  copyToken: vi.fn(),
  chooseToken: vi.fn(),
  clearToken: vi.fn(),
}))
vi.mock('@/platform/services/variables', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/platform/services/variables')>()),
  inspectItemVariables: vi.fn(),
  suggestItemVariables: vi.fn(),
}))

const oauth = await import('@/platform/services/oauth')
const variables = await import('@/platform/services/variables')
const { ItemAuth } = await import('./ItemAuth')
const { useItemSettingsStore } = await import('@/features/item-settings/store')
const { useWorkspacesStore } = await import('@/features/workspaces/store')

const AUTH: RequestAuth = { ...emptyAuth(), type: 'bearer', bearer: { token: '{{team_token}}' } }

const SETTINGS: ItemSettings = {
  id: 'c1',
  kind: 'collection',
  name: 'Billing',
  description: '',
  auth: AUTH,
  headers: [],
  scripts: { preRequest: '', postResponse: '', disabled: [] },
  inheritScripts: null,
}

describe('collection and folder auth variables', () => {
  beforeEach(() => {
    vi.resetAllMocks()
    vi.mocked(oauth.getToken).mockResolvedValue(null)
    useWorkspacesStore.setState({ activeLocalId: 'ws' })
    useItemSettingsStore.getState().reset()
    useItemSettingsStore.setState({
      items: {
        c1: {
          status: 'ready',
          loadError: null,
          base: SETTINGS,
          draft: SETTINGS,
          bulkText: null,
          dirty: false,
          saving: false,
          failure: null,
          stale: false,
          section: 'auth',
          inspection: {
            references: [{ field: 'auth.bearer.token', name: 'team_token', start: 0, end: 14, status: 'resolved', scope: 'collection', displayValue: 't-1', secret: false }],
            variables: [{ name: 'team_token', status: 'resolved', scope: 'collection', displayValue: 't-1', secret: false, usedIn: ['auth.bearer.token'] }],
            scopes: { collection: 'collection:c1' },
          },
        },
      },
    })
  })

  it('highlights the item auth from its inspection and opens the variable card without the request link', async () => {
    render(<ItemAuth slot={{ itemId: 'c1', kind: 'collection', auth: AUTH, onChange: vi.fn() }} />)
    const token = screen.getByRole('textbox', { name: 'Token' })
    await vi.waitFor(() => expect(token.querySelector('[data-tone="success"]')).toHaveTextContent('{{team_token}}'))
    await userEvent.hover(token.querySelector('[data-tone="success"]')!)
    expect(await screen.findByRole('textbox', { name: 'Value of team_token' })).toHaveValue('t-1')
    expect(screen.queryByRole('button', { name: 'Variables in request →' })).not.toBeInTheDocument()
  })

  it('completes names from the item scope', async () => {
    vi.mocked(variables.suggestItemVariables).mockResolvedValue([{ name: 'team_token', scope: 'collection', description: '', secret: false, dynamic: false }])
    render(<ItemAuth slot={{ itemId: 'c1', kind: 'collection', auth: { ...emptyAuth(), type: 'bearer' }, onChange: vi.fn() }} />)
    await userEvent.type(screen.getByRole('textbox', { name: 'Token' }), '{{{{te')
    expect(within(await screen.findByRole('listbox')).getByRole('option', { name: /team_token/ })).toBeInTheDocument()
    expect(variables.suggestItemVariables).toHaveBeenCalledWith('ws', 'c1', 'te')
  })
})
