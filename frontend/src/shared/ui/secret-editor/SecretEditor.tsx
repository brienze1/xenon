import { useState, type ComponentProps } from 'react'
import { cn } from '@/shared/lib/cn'
import { IconButton } from '@/shared/ui/icon-button/IconButton'
import { SingleLineEditor } from '@/shared/ui/single-line-editor/SingleLineEditor'
import styles from './SecretEditor.module.css'

type SecretEditorProps = Omit<ComponentProps<typeof SingleLineEditor>, 'masked'>

const EYE_GLYPH = <span aria-hidden="true">◉</span>

/** A one-line editor for a secret: literal text shows as `•` until revealed; `{{variables}}` always stay readable. */
export function SecretEditor({ className, label, ...props }: SecretEditorProps) {
  const [revealed, setRevealed] = useState(false)
  return (
    <div className={cn(styles.root, className)}>
      <SingleLineEditor {...props} label={label} masked={!revealed} className={styles.editor} />
      <IconButton label={revealed ? `Hide ${label}` : `Show ${label}`} aria-pressed={revealed} className={styles.toggle} onClick={() => setRevealed(!revealed)}>
        {EYE_GLYPH}
      </IconButton>
    </div>
  )
}
