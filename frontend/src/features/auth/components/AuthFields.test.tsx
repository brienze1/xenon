import { render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { emptyAuth, type OAuth2Grant, type RequestAuth } from '@/platform/mappers/request'
import type { CompletionSource, EditorDecoration } from '@/shared/ui/code-editor/editor-extensions'
import type { AuthFieldVariables } from '@/features/auth/model'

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
const { AuthEditor } = await import('./AuthEditor')
const { useWorkspacesStore } = await import('@/features/workspaces/store')

const REFERENCE = '{{v}}'

/** Every field gets one decoration whose tooltip is its own field name, so a mark proves the field is wired by name. */
function fakeVariables(completionSource: CompletionSource = vi.fn(async () => null)): AuthFieldVariables {
  return {
    decorationsOf: (field: string): EditorDecoration[] => [{ from: 0, to: REFERENCE.length, tone: 'danger', tooltip: field }],
    completionSource,
  }
}

function renderAuth(auth: RequestAuth, variables: AuthFieldVariables = fakeVariables()) {
  return render(<AuthEditor auth={auth} ownerId="owner-1" kind="request" onChange={vi.fn()} variables={variables} />)
}

async function expectMarked(fields: string[]) {
  for (const field of fields) {
    expect(await screen.findByTitle(field), field).toHaveTextContent(REFERENCE)
  }
}

function oauth2Auth(grantType: OAuth2Grant): RequestAuth {
  const auth = emptyAuth()
  const row = { key: REFERENCE, value: REFERENCE, enabled: true, sendAs: 'request_body' as const }
  return {
    ...auth,
    type: 'oauth2',
    oauth2: {
      ...auth.oauth2,
      grantType,
      tokenName: REFERENCE,
      redirectUri: REFERENCE,
      authUrl: REFERENCE,
      accessTokenUrl: REFERENCE,
      refreshTokenUrl: REFERENCE,
      clientId: REFERENCE,
      clientSecret: REFERENCE,
      username: REFERENCE,
      password: REFERENCE,
      codeVerifier: REFERENCE,
      scope: REFERENCE,
      state: REFERENCE,
      headerPrefix: REFERENCE,
      audience: REFERENCE,
      resource: REFERENCE,
      authRequestParams: [{ ...row, sendAs: 'request_url' }],
      tokenRequestParams: [row],
      refreshRequestParams: [row],
    },
  }
}

describe('Authorization tab variable fields', () => {
  beforeEach(() => {
    vi.resetAllMocks()
    vi.mocked(oauth.getToken).mockResolvedValue(null)
    useWorkspacesStore.setState({ activeLocalId: 'ws' })
  })

  it('marks Bearer, Basic and API key fields by their field names', async () => {
    const { unmount } = renderAuth({ ...emptyAuth(), type: 'bearer', bearer: { token: REFERENCE } })
    await expectMarked(['auth.bearer.token'])
    unmount()
    const basic = renderAuth({ ...emptyAuth(), type: 'basic', basic: { username: REFERENCE, password: REFERENCE } })
    await expectMarked(['auth.basic.username', 'auth.basic.password'])
    basic.unmount()
    renderAuth({ ...emptyAuth(), type: 'apikey', apikey: { key: REFERENCE, value: REFERENCE, in: 'header' } })
    await expectMarked(['auth.apikey.key', 'auth.apikey.value'])
  })

  it('marks every OAuth 2.0 field, parameter rows included', async () => {
    const browser = renderAuth(oauth2Auth('authorization_code_with_pkce'))
    await expectMarked([
      'auth.oauth2.tokenName',
      'auth.oauth2.redirectUri',
      'auth.oauth2.authUrl',
      'auth.oauth2.accessTokenUrl',
      'auth.oauth2.clientId',
      'auth.oauth2.clientSecret',
      'auth.oauth2.codeVerifier',
      'auth.oauth2.scope',
      'auth.oauth2.state',
      'auth.oauth2.headerPrefix',
      'auth.oauth2.refreshTokenUrl',
      'auth.oauth2.audience',
      'auth.oauth2.resource',
      'auth.oauth2.authRequestParams.0.key',
      'auth.oauth2.authRequestParams.0.value',
      'auth.oauth2.tokenRequestParams.0.key',
      'auth.oauth2.tokenRequestParams.0.value',
      'auth.oauth2.refreshRequestParams.0.key',
      'auth.oauth2.refreshRequestParams.0.value',
    ])
    browser.unmount()
    renderAuth(oauth2Auth('password_credentials'))
    await expectMarked(['auth.oauth2.username', 'auth.oauth2.password'])
    expect(screen.getByRole('textbox', { name: 'Token request key 1' })).toBeInTheDocument()
    expect(screen.getByRole('textbox', { name: 'Token request value 1' })).toBeInTheDocument()
  })

  it('marks every AWS Signature and Digest field', async () => {
    const aws = renderAuth({ ...emptyAuth(), type: 'awsv4', awsv4: { accessKey: REFERENCE, secretKey: REFERENCE, sessionToken: REFERENCE, region: REFERENCE, service: REFERENCE, addAuthDataToQuery: false } })
    await expectMarked(['auth.awsv4.accessKey', 'auth.awsv4.secretKey', 'auth.awsv4.sessionToken', 'auth.awsv4.region', 'auth.awsv4.service'])
    aws.unmount()
    const auth = emptyAuth()
    renderAuth({
      ...auth,
      type: 'digest',
      digest: { ...auth.digest, username: REFERENCE, password: REFERENCE, realm: REFERENCE, nonce: REFERENCE, nonceCount: REFERENCE, clientNonce: REFERENCE, opaque: REFERENCE },
    })
    await expectMarked(['auth.digest.username', 'auth.digest.password', 'auth.digest.realm', 'auth.digest.nonce', 'auth.digest.nonceCount', 'auth.digest.clientNonce', 'auth.digest.opaque'])
  })

  it.each([
    ['Basic', { ...emptyAuth(), type: 'basic', basic: { username: '', password: 'pa55' } } as RequestAuth, ['Password']],
    ['OAuth 2.0', { ...oauth2Auth('password_credentials'), oauth2: { ...oauth2Auth('password_credentials').oauth2, clientSecret: 'pa55', password: 'pa55' } } as RequestAuth, ['Client secret', 'Password']],
    ['AWS Signature', { ...emptyAuth(), type: 'awsv4', awsv4: { ...emptyAuth().awsv4, secretKey: 'pa55', sessionToken: 'pa55' } } as RequestAuth, ['Secret key', 'Session token']],
    ['Digest', { ...emptyAuth(), type: 'digest', digest: { ...emptyAuth().digest, password: 'pa55' } } as RequestAuth, ['Password']],
  ])('masks the %s secret fields behind a reveal toggle', async (_type, auth, labels) => {
    renderAuth(auth)
    for (const label of labels) {
      const textbox = screen.getByRole('textbox', { name: label })
      await waitFor(() => expect(textbox).toHaveTextContent('••••'))
      expect(textbox.textContent).not.toContain('pa55')
      expect(screen.getByRole('button', { name: `Show ${label}` })).toHaveAttribute('aria-pressed', 'false')
    }
  })

  it('moves focus from Username to Password to its reveal toggle with Tab', async () => {
    const user = userEvent.setup()
    renderAuth({ ...emptyAuth(), type: 'basic' })
    await user.click(screen.getByRole('textbox', { name: 'Username' }))
    await user.tab()
    expect(screen.getByRole('textbox', { name: 'Password' })).toHaveFocus()
    await user.tab()
    expect(screen.getByRole('button', { name: 'Show Password' })).toHaveFocus()
  })

  it('offers the completion source in an auth field', async () => {
    const source: CompletionSource = vi.fn(async (text: string, position: number) =>
      text.endsWith('{{to') ? { from: position - 2, options: [{ label: 'token', detail: 'Environment: dev', apply: 'token}}' }] } : null,
    )
    renderAuth({ ...emptyAuth(), type: 'bearer' }, fakeVariables(source))
    await userEvent.type(screen.getByRole('textbox', { name: 'Token' }), '{{{{to')
    expect(within(await screen.findByRole('listbox')).getByRole('option', { name: /token/ })).toHaveTextContent('Environment: dev')
  })
})
