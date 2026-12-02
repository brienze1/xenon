import { SecretEditor } from '@/shared/ui/secret-editor/SecretEditor'
import { SingleLineEditor } from '@/shared/ui/single-line-editor/SingleLineEditor'
import type { AuthFieldVariables } from '@/features/auth/model'
import styles from './AuthForm.module.css'

interface AuthTextFieldProps {
  label: string
  /** The field's inspection name, e.g. `auth.basic.password`. */
  field: string
  value: string
  placeholder?: string
  /** Masks literal text behind a reveal toggle; `{{variables}}` stay readable. */
  secret?: boolean
  variables?: AuthFieldVariables
  onChange: (value: string) => void
}

/** One auth text field: a one-line editor that highlights and completes `{{variables}}` like the URL bar. */
export function AuthTextField({ label, field, value, placeholder, secret = false, variables, onChange }: AuthTextFieldProps) {
  const Editor = secret ? SecretEditor : SingleLineEditor
  return (
    <div className={styles.field}>
      <span aria-hidden="true">{label}</span>
      <Editor
        label={label}
        value={value}
        placeholder={placeholder}
        decorations={variables?.decorationsOf(field)}
        completionSource={variables?.completionSource}
        className={styles.editor}
        onChange={onChange}
      />
    </div>
  )
}
