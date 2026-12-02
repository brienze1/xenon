import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { useState } from 'react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { emptyAuth, type OAuth2Auth } from '@/platform/mappers/request'

vi.mock('@/platform/services/oauth', () => ({
  getNewToken: vi.fn(),
  refreshToken: vi.fn(),
  getToken: vi.fn(),
  revealToken: vi.fn(),
  copyToken: vi.fn(),
  chooseToken: vi.fn(),
  clearToken: vi.fn(),
}))

const oauth = await import('@/platform/services/oauth')
const { OAuth2Form } = await import('./OAuth2Form')
const { useWorkspacesStore } = await import('@/features/workspaces/store')

let latest: OAuth2Auth = emptyAuth().oauth2

/** Editors are found by their aria-label: role queries rebuild the accessibility tree of every editor and are slow. */
const EDITOR_FIELD = { selector: '[role=textbox]' }

/** Pastes the text into a field: typing it key by key into the editor is slow enough to time out under a loaded run. */
async function fill(field: HTMLElement, text: string) {
  await userEvent.click(field)
  await userEvent.paste(text)
}

function Harness({ initial }: { initial: OAuth2Auth }) {
  const [oauth2, setOAuth2] = useState(initial)
  return (
    <OAuth2Form
      oauth2={oauth2}
      ownerId="c1"
      onChange={(next) => {
        latest = next
        setOAuth2(next)
      }}
    />
  )
}

describe('OAuth2Form', () => {
  beforeEach(() => {
    vi.resetAllMocks()
    vi.mocked(oauth.getToken).mockResolvedValue(null)
    useWorkspacesStore.setState({ activeLocalId: 'ws' })
  })

  it('shows the fields of each grant and flags the legacy ones', async () => {
    const user = userEvent.setup()
    render(<Harness initial={emptyAuth().oauth2} />)
    expect(screen.getByLabelText('Callback URL', EDITOR_FIELD)).toHaveTextContent('http://127.0.0.1:53682/callback')
    expect(screen.getByLabelText('Auth URL', EDITOR_FIELD)).toBeInTheDocument()
    expect(screen.queryByLabelText('Code verifier', EDITOR_FIELD)).not.toBeInTheDocument()
    const grant = screen.getByRole('combobox', { name: /Grant type/ })
    await user.selectOptions(grant, 'authorization_code_with_pkce')
    expect(screen.getByLabelText('Code verifier', EDITOR_FIELD)).toBeInTheDocument()
    await user.selectOptions(screen.getByRole('combobox', { name: 'Code challenge method' }), 'plain')
    await user.selectOptions(grant, 'implicit')
    expect(screen.getByText('Legacy')).toBeInTheDocument()
    expect(screen.queryByLabelText('Access token URL', EDITOR_FIELD)).not.toBeInTheDocument()
    await user.selectOptions(grant, 'password_credentials')
    expect(screen.getByText('Legacy')).toBeInTheDocument()
    await fill(screen.getByLabelText('Username', EDITOR_FIELD), 'ana')
    await user.selectOptions(grant, 'client_credentials')
    expect(screen.queryByText('Legacy')).not.toBeInTheDocument()
    expect(screen.queryByLabelText('Callback URL', EDITOR_FIELD)).not.toBeInTheDocument()
    expect(screen.queryByLabelText('State', EDITOR_FIELD)).not.toBeInTheDocument()
    expect(latest).toMatchObject({ grantType: 'client_credentials', challengeAlgorithm: 'plain', username: 'ana' })
  })

  it('edits the token request settings and parameters', async () => {
    const user = userEvent.setup()
    render(<Harness initial={{ ...emptyAuth().oauth2, grantType: 'client_credentials' }} />)
    await fill(screen.getByLabelText('Access token URL', EDITOR_FIELD), 'https://sso/token')
    await fill(screen.getByLabelText('Client ID', EDITOR_FIELD), 'xenon')
    await fill(screen.getByLabelText('Client secret', EDITOR_FIELD), '{{secret}}')
    await fill(screen.getByLabelText('Scope', EDITOR_FIELD), 'api')
    await user.selectOptions(screen.getByRole('combobox', { name: 'Client authentication' }), 'body')
    await userEvent.type(screen.getByLabelText('Header prefix', EDITOR_FIELD), '{Control>}a{/Control}Token')
    await user.selectOptions(screen.getByRole('combobox', { name: 'Add auth data to' }), 'queryParams')
    expect(screen.queryByLabelText('Header prefix', EDITOR_FIELD)).not.toBeInTheDocument()
    await user.click(screen.getByRole('checkbox', { name: 'Refresh the token automatically when it expires' }))
    await user.click(screen.getByText('Advanced'))
    await fill(screen.getByLabelText('Refresh token URL', EDITOR_FIELD), 'https://sso/refresh')
    await fill(screen.getByLabelText('Audience', EDITOR_FIELD), 'aud')
    await fill(screen.getByLabelText('Resource', EDITOR_FIELD), 'res')
    const token = screen.getByRole('group', { name: 'Token request' })
    await user.click(within(token).getByRole('button', { name: 'Add Parameter' }))
    await fill(within(token).getByLabelText('Token request key 1', EDITOR_FIELD), 'tenant')
    await fill(within(token).getByLabelText('Token request value 1', EDITOR_FIELD), 'acme')
    await user.selectOptions(within(token).getByRole('combobox', { name: 'Token request send as 1' }), 'request_header')
    await user.click(within(token).getByRole('checkbox', { name: 'Enable Token request row 1' }))
    const refresh = screen.getByRole('group', { name: 'Refresh request' })
    await user.click(within(refresh).getByRole('button', { name: 'Add Parameter' }))
    await user.click(within(refresh).getByRole('button', { name: 'Remove Refresh request row 1' }))
    expect(latest).toMatchObject({
      accessTokenUrl: 'https://sso/token',
      clientId: 'xenon',
      clientSecret: '{{secret}}',
      scope: 'api',
      clientAuthentication: 'body',
      headerPrefix: 'Token',
      addTokenTo: 'queryParams',
      autoRefresh: false,
      refreshTokenUrl: 'https://sso/refresh',
      audience: 'aud',
      resource: 'res',
      tokenRequestParams: [{ key: 'tenant', value: 'acme', sendAs: 'request_header', enabled: false }],
      refreshRequestParams: [],
    })
    expect(screen.queryByRole('group', { name: 'Auth request' })).not.toBeInTheDocument()
  })

  it('explains Postman\'s callback and switches to the loopback URL', async () => {
    const user = userEvent.setup()
    render(<Harness initial={{ ...emptyAuth().oauth2, redirectUri: 'https://oauth.pstmn.io/v1/callback', usesPostmanCallback: true, suggestedCallback: 'http://127.0.0.1:53682/callback' }} />)
    expect(screen.getByRole('status')).toHaveTextContent("Postman's web callback cannot reach Xenon. Register this callback URL with your provider: http://127.0.0.1:53682/callback")
    await user.click(screen.getByRole('button', { name: 'Use This Callback' }))
    expect(screen.getByLabelText('Callback URL', EDITOR_FIELD)).toHaveTextContent('http://127.0.0.1:53682/callback')
    expect(screen.queryByText(/Postman's web callback/)).not.toBeInTheDocument()
    await fill(screen.getByLabelText('State', EDITOR_FIELD), 's')
    const auth = screen.getByRole('group', { name: 'Auth request' })
    await user.click(within(auth).getByRole('button', { name: 'Add Parameter' }))
    expect(latest.authRequestParams).toEqual([{ key: '', value: '', enabled: true, sendAs: 'request_url' }])
    expect(latest.state).toBe('s')
  })
})
