import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { DecorationCardContext } from '@/shared/ui/code-editor/decoration-card-context'
import type { CompletionSource, EditorDecoration } from '@/shared/ui/code-editor/editor-extensions'
import { SingleLineEditor } from './SingleLineEditor'

/** CodeMirror ignores keys for a moment after the list opens (autocompletion `interactionDelay`). */
const COMPLETION_INTERACTION_DELAY_MS = 100

describe('SingleLineEditor', () => {
  it('is a labelled one-line textbox that reports typing and Enter', async () => {
    const onChange = vi.fn()
    const onEnter = vi.fn()
    render(<SingleLineEditor value="" label="Request URL" onChange={onChange} onEnter={onEnter} />)
    const textbox = screen.getByRole('textbox', { name: 'Request URL' })
    expect(textbox).toHaveAttribute('aria-multiline', 'false')
    await userEvent.type(textbox, 'ab{Enter}')
    expect(onChange).toHaveBeenLastCalledWith('ab')
    expect(onEnter).toHaveBeenCalledTimes(1)
    expect(textbox).toHaveTextContent('ab')
  })

  it('turns pasted line breaks into spaces', async () => {
    const onChange = vi.fn()
    render(<SingleLineEditor value="" label="Value" onChange={onChange} />)
    await userEvent.click(screen.getByRole('textbox', { name: 'Value' }))
    await userEvent.paste('a\nb\r\nc')
    expect(onChange).toHaveBeenLastCalledWith('a b c')
  })

  it('follows the value prop without echoing it through onChange', async () => {
    const onChange = vi.fn()
    const { rerender } = render(<SingleLineEditor value="one" label="Value" onChange={onChange} />)
    rerender(<SingleLineEditor value="two" label="Value" onChange={onChange} />)
    await waitFor(() => expect(screen.getByRole('textbox', { name: 'Value' })).toHaveTextContent('two'))
    expect(onChange).not.toHaveBeenCalled()
  })

  it('marks decorated ranges with their tooltip', async () => {
    const decorations: EditorDecoration[] = [
      { from: 0, to: 6, tone: 'success', tooltip: 'resolved' },
      { from: 7, to: 13, tone: 'danger', tooltip: 'missing' },
      { from: 20, to: 30, tone: 'info', tooltip: 'out of range' },
    ]
    const { rerender } = render(<SingleLineEditor value="{{ok}}/{{no}}" label="Value" onChange={vi.fn()} decorations={decorations} />)
    expect(await screen.findByTitle('resolved')).toHaveTextContent('{{ok}}')
    expect(screen.getByTitle('missing')).toHaveTextContent('{{no}}')
    expect(screen.queryByTitle('out of range')).not.toBeInTheDocument()
    rerender(<SingleLineEditor value="{{ok}}/{{no}}" label="Value" onChange={vi.fn()} decorations={[]} />)
    await waitFor(() => expect(screen.queryByTitle('resolved')).not.toBeInTheDocument())
    expect(screen.queryByTitle('missing')).not.toBeInTheDocument()
  })

  it('offers the completion source options and applies the chosen one', async () => {
    const source: CompletionSource = vi.fn(async (text: string, position: number) =>
      text.endsWith('{{ba') ? { from: position - 2, options: [{ label: 'base_url', detail: 'Environment', apply: 'base_url}}' }] } : null,
    )
    const onChange = vi.fn()
    render(<SingleLineEditor value="" label="Request URL" onChange={onChange} completionSource={source} />)
    await userEvent.type(screen.getByRole('textbox', { name: 'Request URL' }), '{{{{ba')
    const option = await screen.findByRole('option', { name: /base_url/ })
    expect(option).toHaveTextContent('Environment')
    await new Promise((resolve) => setTimeout(resolve, COMPLETION_INTERACTION_DELAY_MS))
    await userEvent.keyboard('{Enter}')
    await waitFor(() => expect(onChange).toHaveBeenLastCalledWith('{{base_url}}'))
    expect(source).toHaveBeenCalledWith('{{ba', 4)
  })

  it('opens the completion list outside the editor so no ancestor can clip it', async () => {
    const source: CompletionSource = vi.fn(async (_text: string, position: number) => ({ from: position, options: [{ label: 'token', detail: 'Environment', apply: 'token}}' }] }))
    render(
      <div style={{ overflow: 'hidden', transform: 'translateZ(0)' }}>
        <SingleLineEditor value="" label="Token" onChange={vi.fn()} completionSource={source} />
      </div>,
    )
    const textbox = screen.getByRole('textbox', { name: 'Token' })
    await userEvent.type(textbox, '{{{{t')
    const listbox = await screen.findByRole('listbox')
    expect(textbox.closest('.cm-editor')).not.toContainElement(listbox)
  })

  it('reports the selection', async () => {
    const onSelectionChange = vi.fn()
    render(<SingleLineEditor value="Bearer abc" label="Value" onChange={vi.fn()} onSelectionChange={onSelectionChange} />)
    await userEvent.click(screen.getByRole('textbox', { name: 'Value' }))
    await userEvent.keyboard('{Control>}a{/Control}')
    expect(onSelectionChange).toHaveBeenLastCalledWith({ from: 0, to: 10, text: 'Bearer abc' })
  })

  it('opens the card of a decoration on hover, keeps it while focused inside, and closes it on Escape', async () => {
    const decorations: EditorDecoration[] = [{ from: 0, to: 6, tone: 'danger', tooltip: 'Unresolved', card: 'no' }]
    const renderCard = (card: string, close: () => void) => (
      <div>
        <input aria-label={`Card for ${card}`} />
        <button type="button" onClick={close}>
          Done
        </button>
      </div>
    )
    render(
      <DecorationCardContext value={renderCard}>
        <SingleLineEditor value="{{no}}/x" label="Value" onChange={vi.fn()} decorations={decorations} />
      </DecorationCardContext>,
    )
    const marked = await screen.findByText('{{no}}')
    expect(marked).not.toHaveAttribute('title')
    await userEvent.hover(marked)
    const input = await screen.findByRole('textbox', { name: 'Card for no' })
    await userEvent.click(input)
    await userEvent.unhover(marked)
    await new Promise((resolve) => setTimeout(resolve, 400))
    expect(input).toBeInTheDocument()
    await userEvent.keyboard('{Escape}')
    expect(screen.queryByRole('textbox', { name: 'Card for no' })).not.toBeInTheDocument()
    await userEvent.hover(marked)
    await userEvent.click(await screen.findByRole('button', { name: 'Done' }))
    expect(screen.queryByRole('button', { name: 'Done' })).not.toBeInTheDocument()
  })

  it('masks literal text but keeps references readable and decorated when masked', async () => {
    const onChange = vi.fn()
    const decorations: EditorDecoration[] = [{ from: 4, to: 9, tone: 'success', tooltip: 'resolved' }]
    render(<SingleLineEditor value="pa55{{x}}" label="Password" onChange={onChange} decorations={decorations} masked />)
    const textbox = screen.getByRole('textbox', { name: 'Password' })
    await waitFor(() => expect(textbox).toHaveTextContent('••••{{x}}'))
    expect(textbox.textContent).not.toContain('pa55')
    expect(await screen.findByTitle('resolved')).toHaveTextContent('{{x}}')
    await userEvent.click(textbox)
    await userEvent.keyboard('{End}9')
    expect(onChange).toHaveBeenLastCalledWith('pa55{{x}}9')
  })

  it('blocks copy, cut and dragging text out only while masked', () => {
    const { rerender } = render(<SingleLineEditor value="pa55" label="Password" onChange={vi.fn()} masked />)
    const textbox = screen.getByRole('textbox', { name: 'Password' })
    for (const type of ['copy', 'cut', 'dragstart']) {
      const event = new Event(type, { bubbles: true, cancelable: true })
      textbox.dispatchEvent(event)
      expect(event.defaultPrevented, type).toBe(true)
    }
    rerender(<SingleLineEditor value="pa55" label="Password" onChange={vi.fn()} />)
    expect(screen.getByRole('textbox', { name: 'Password' })).toHaveTextContent('pa55')
    for (const type of ['copy', 'cut', 'dragstart']) {
      const event = new Event(type, { bubbles: true, cancelable: true })
      screen.getByRole('textbox', { name: 'Password' }).dispatchEvent(event)
      expect(event.defaultPrevented, type).toBe(false)
    }
  })
})
