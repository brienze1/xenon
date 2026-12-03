import { history, historyKeymap, defaultKeymap } from '@codemirror/commands'
import { Annotation, Compartment, EditorState, Prec, StateField, type Range } from '@codemirror/state'
import { Decoration, EditorView, WidgetType, keymap, placeholder as placeholderExtension, tooltips, type DecorationSet } from '@codemirror/view'
import { useEffect, useImperativeHandle, useRef, type Ref } from 'react'
import { cn } from '@/shared/lib/cn'
import { DecorationCards } from '@/shared/ui/code-editor/DecorationCards'
import {
  completionExtension,
  decorationsEffect,
  decorationsExtension,
  selectionListener,
  toneTheme,
  type CompletionSource,
  type EditorDecoration,
  type EditorSelection,
} from '@/shared/ui/code-editor/editor-extensions'
import { maskedRanges } from './masked-ranges'
import styles from './SingleLineEditor.module.css'

interface SingleLineEditorProps {
  value: string
  label: string
  onChange: (value: string) => void
  /** Enter without a modifier (and with no suggestion open). */
  onEnter?: () => void
  placeholder?: string
  decorations?: readonly EditorDecoration[]
  completionSource?: CompletionSource
  onSelectionChange?: (selection: EditorSelection) => void
  /** Sees pasted text first; returning true means it was handled and nothing is inserted. */
  onPaste?: (text: string) => boolean
  className?: string
  /** Shows literal text as `•` (references stay readable) and blocks copy, cut and drag-out: for secret fields. */
  masked?: boolean
  ref?: Ref<SingleLineEditorHandle>
}

export interface SingleLineEditorHandle {
  focus: () => void
}

const NO_DECORATIONS: readonly EditorDecoration[] = []

/** Marks value updates coming from props, so they are not echoed back through onChange. */
const fromProps = Annotation.define<boolean>()

const LINE_BREAKS = /[\r\n]+/g

const theme = EditorView.theme(
  {
    '&': { backgroundColor: 'transparent', color: 'var(--color-text)', fontSize: 'var(--font-size-sm)' },
    '.cm-content': { fontFamily: 'var(--font-mono)', caretColor: 'var(--neon-cyan)', padding: '0' },
    '.cm-line': { padding: '0' },
    '.cm-scroller': { overflowX: 'auto', overflowY: 'hidden', scrollbarWidth: 'none' },
    '.cm-placeholder': { color: 'var(--color-text-muted)' },
    '&.cm-focused .cm-selectionBackground, .cm-selectionBackground': { backgroundColor: 'var(--color-selection)' },
  },
  { dark: true },
)

/** Keeps the document on one line: pasted or typed line breaks become spaces. */
const singleLine = EditorState.transactionFilter.of((transaction) => {
  if (!transaction.docChanged || transaction.newDoc.lines === 1) {
    return transaction
  }
  const changes: Array<{ from: number; to: number; insert: string }> = []
  transaction.changes.iterChanges((fromA, toA, _fromB, _toB, inserted) => {
    changes.push({ from: fromA, to: toA, insert: inserted.toString().replace(LINE_BREAKS, ' ') })
  })
  return [{ changes, selection: transaction.selection, scrollIntoView: transaction.scrollIntoView }]
})

class MaskWidget extends WidgetType {
  constructor(readonly units: number) {
    super()
  }

  override eq(other: MaskWidget) {
    return other.units === this.units
  }

  toDOM(): HTMLElement {
    const span = document.createElement('span')
    span.textContent = '•'.repeat(this.units)
    return span
  }
}

function maskDecorations(state: EditorState): DecorationSet {
  const text = state.doc.toString()
  const ranges: Range<Decoration>[] = []
  for (const masked of maskedRanges(text, state.selection.main.head)) {
    let position = masked.from
    while (position < masked.to) {
      const units = (text.codePointAt(position) ?? 0) > 0xffff ? 2 : 1
      ranges.push(Decoration.replace({ widget: new MaskWidget(units) }).range(position, position + units))
      position += units
    }
  }
  return Decoration.set(ranges)
}

/** Replaces every masked character with a `•`, so the secret is neither rendered nor in the accessible text. */
const maskField = StateField.define<DecorationSet>({
  create: maskDecorations,
  update: (decorations, transaction) => (transaction.docChanged || transaction.selection ? maskDecorations(transaction.state) : decorations),
  provide: (field) => EditorView.decorations.from(field),
})

const masking = new Compartment()

/** The completion list lives in the page body: inside a field (`overflow: hidden`) a transformed ancestor clips it. */
const unclippedTooltips = tooltips({ parent: document.body })

const CLIPBOARD_EVENTS = ['copy', 'cut', 'dragstart'] as const

/** A one-line code input (URL bar, table cells) with optional decorations and completion. */
export function SingleLineEditor({
  value,
  label,
  onChange,
  onEnter,
  placeholder = '',
  decorations = NO_DECORATIONS,
  completionSource,
  onSelectionChange,
  onPaste,
  className,
  masked = false,
  ref,
}: SingleLineEditorProps) {
  const containerRef = useRef<HTMLDivElement>(null)
  const viewRef = useRef<EditorView | null>(null)
  /** Texts reported through onChange that the value prop has not caught up with yet. */
  const emitted = useRef<string[]>([])
  const callbacks = useRef({ onChange, onEnter, completionSource, onSelectionChange, onPaste, masked })

  useEffect(() => {
    callbacks.current = { onChange, onEnter, completionSource, onSelectionChange, onPaste, masked }
  }, [onChange, onEnter, completionSource, onSelectionChange, onPaste, masked])

  useEffect(() => {
    const view = new EditorView({
      parent: containerRef.current as HTMLDivElement,
      state: EditorState.create({
        doc: value,
        extensions: [
          history(),
          singleLine,
          Prec.high(
            keymap.of([
              {
                key: 'Enter',
                run: () => {
                  callbacks.current.onEnter?.()
                  return true
                },
              },
            ]),
          ),
          keymap.of([...defaultKeymap, ...historyKeymap]),
          unclippedTooltips,
          masking.of(masked ? maskField : []),
          EditorView.domEventHandlers({
            ...Object.fromEntries(
              CLIPBOARD_EVENTS.map((type) => [
                type,
                (event: Event) => {
                  if (!callbacks.current.masked) {
                    return false
                  }
                  event.preventDefault()
                  return true
                },
              ]),
            ),
            paste: (event) => {
              const text = event.clipboardData?.getData('text/plain') ?? ''
              if (text === '' || callbacks.current.onPaste?.(text) !== true) {
                return false
              }
              event.preventDefault()
              return true
            },
          }),
          decorationsExtension(),
          completionExtension(() => callbacks.current.completionSource),
          selectionListener(() => callbacks.current.onSelectionChange),
          placeholderExtension(placeholder),
          EditorView.contentAttributes.of({ 'aria-label': label, 'aria-multiline': 'false', translate: 'no', spellcheck: 'false' }),
          EditorView.updateListener.of((update) => {
            if (update.docChanged && !update.transactions.some((transaction) => transaction.annotation(fromProps))) {
              const text = update.state.doc.toString()
              emitted.current.push(text)
              callbacks.current.onChange(text)
            }
          }),
          theme,
          toneTheme,
        ],
      }),
    })
    viewRef.current = view
    return () => {
      view.destroy()
      viewRef.current = null
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps -- the view is created once per label; value and decorations sync below
  }, [label, placeholder])

  useEffect(() => {
    viewRef.current?.dispatch({ effects: masking.reconfigure(masked ? maskField : []) })
  }, [masked])

  useImperativeHandle(ref, () => ({ focus: () => viewRef.current?.focus() }), [])

  const decorationsRef = useRef(decorations)

  // A value equal to text this editor reported earlier is the parent catching up, not a new value: applying it would
  // undo the keystrokes typed since. Only a value from outside (or new decorations) dispatches, and the decorations
  // ride along with the new text so ranges beyond the old length still apply.
  useEffect(() => {
    const view = viewRef.current
    const echo = emitted.current.lastIndexOf(value)
    if (echo >= 0) {
      emitted.current = emitted.current.slice(echo + 1)
      return
    }
    emitted.current = []
    if (view && view.state.doc.toString() !== value) {
      view.dispatch({
        changes: { from: 0, to: view.state.doc.length, insert: value },
        effects: decorationsEffect(decorationsRef.current),
        annotations: fromProps.of(true),
      })
    }
  }, [value])

  useEffect(() => {
    decorationsRef.current = decorations
    viewRef.current?.dispatch({ effects: decorationsEffect(decorations) })
  }, [decorations])

  return (
    <>
      <div ref={containerRef} className={cn(styles.root, className)} />
      <DecorationCards host={containerRef} />
    </>
  )
}
