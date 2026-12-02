import type { ApiKeyAuth, ApiKeyLocation } from '@/platform/mappers/request'
import type { AuthFieldVariables } from '@/features/auth/model'
import styles from './AuthForm.module.css'
import { AuthTextField } from './AuthTextField'

interface ApiKeyFormProps {
  apikey: ApiKeyAuth
  variables?: AuthFieldVariables
  onChange: (apikey: ApiKeyAuth) => void
}

export function ApiKeyForm({ apikey, variables, onChange }: ApiKeyFormProps) {
  return (
    <div className={styles.form}>
      <div className={styles.row}>
        <AuthTextField label="Key" field="auth.apikey.key" value={apikey.key} placeholder="X-Api-Key…" variables={variables} onChange={(key) => onChange({ ...apikey, key })} />
        <AuthTextField label="Value" field="auth.apikey.value" value={apikey.value} placeholder="{{api_key}}…" variables={variables} onChange={(value) => onChange({ ...apikey, value })} />
      </div>
      <label className={styles.field}>
        Add to
        <select name="apikey-in" className={styles.select} value={apikey.in} onChange={(event) => onChange({ ...apikey, in: event.target.value as ApiKeyLocation })}>
          <option value="header">Header</option>
          <option value="query">Query params</option>
        </select>
      </label>
      <p className={styles.note}>A header with the same name (in any case) or a query parameter with the same key is replaced.</p>
    </div>
  )
}
