import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { CompletionSource } from '@/shared/ui/code-editor/editor-extensions'
import { SecretEditor } from './SecretEditor'

describe('SecretEditor', () => {
  it('starts masked and reveals the literal text with a labelled toggle', async () => {
    render(<SecretEditor value="pa55{{x}}" label="Password" onChange={vi.fn()} />)
    const textbox = screen.getByRole('textbox', { name: 'Password' })
    await waitFor(() => expect(textbox).toHaveTextContent('••••{{x}}'))
    const show = screen.getByRole('button', { name: 'Show Password' })
    expect(show).toHaveAttribute('aria-pressed', 'false')
    await userEvent.click(show)
    await waitFor(() => expect(textbox).toHaveTextContent('pa55{{x}}'))
    const hide = screen.getByRole('button', { name: 'Hide Password' })
    expect(hide).toHaveAttribute('aria-pressed', 'true')
    await userEvent.click(hide)
    await waitFor(() => expect(textbox).toHaveTextContent('••••{{x}}'))
  })

  it('starts masked again when it is mounted again', async () => {
    const { unmount } = render(<SecretEditor value="pa55" label="Password" onChange={vi.fn()} />)
    await userEvent.click(screen.getByRole('button', { name: 'Show Password' }))
    unmount()
    render(<SecretEditor value="pa55" label="Password" onChange={vi.fn()} />)
    await waitFor(() => expect(screen.getByRole('textbox', { name: 'Password' })).toHaveTextContent('••••'))
    expect(screen.getByRole('button', { name: 'Show Password' })).toBeInTheDocument()
  })

  it('offers completion while masked', async () => {
    const source: CompletionSource = vi.fn(async (text: string, position: number) =>
      text.endsWith('{{to') ? { from: position - 2, options: [{ label: 'token', detail: 'Environment', apply: 'token}}' }] } : null,
    )
    render(<SecretEditor value="" label="Password" onChange={vi.fn()} completionSource={source} />)
    await userEvent.type(screen.getByRole('textbox', { name: 'Password' }), '{{{{to')
    expect(await screen.findByRole('option', { name: /token/ })).toBeInTheDocument()
    expect(screen.getByRole('textbox', { name: 'Password' })).toHaveTextContent('{{to')
  })
})
