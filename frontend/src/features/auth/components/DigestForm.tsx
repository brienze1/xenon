import { DIGEST_ALGORITHMS, type DigestAlgorithm, type DigestAuth, type DigestQop } from '@/platform/mappers/request'
import type { AuthFieldVariables } from '@/features/auth/model'
import styles from './AuthForm.module.css'
import { AuthTextField } from './AuthTextField'

interface DigestFormProps {
  digest: DigestAuth
  variables?: AuthFieldVariables
  onChange: (digest: DigestAuth) => void
}

type DigestText = 'username' | 'password' | 'realm' | 'nonce' | 'opaque' | 'nonceCount' | 'clientNonce'

export function DigestForm({ digest, variables, onChange }: DigestFormProps) {
  const text = (key: DigestText) => (value: string) => onChange({ ...digest, [key]: value })
  const field = (label: string, key: DigestText, placeholder?: string) => (
    <AuthTextField label={label} field={`auth.digest.${key}`} value={digest[key]} placeholder={placeholder} variables={variables} onChange={text(key)} />
  )
  return (
    <div className={styles.form}>
      <div className={styles.row}>
        {field('Username', 'username')}
        <AuthTextField label="Password" field="auth.digest.password" value={digest.password} secret variables={variables} onChange={text('password')} />
      </div>
      <label className={styles.check}>
        <input type="checkbox" name="digest-disable-retry" checked={digest.disableRetryRequest} onChange={(event) => onChange({ ...digest, disableRetryRequest: event.target.checked })} />
        Disable retrying the request (send without answering the challenge)
      </label>
      <details className={styles.advanced}>
        <summary>Advanced</summary>
        <p className={styles.note}>These are filled from the server&apos;s challenge on the first send; type them only to answer on the first request.</p>
        <div className={styles.row}>
          {field('Realm', 'realm')}
          {field('Nonce', 'nonce')}
        </div>
        <div className={styles.row}>
          <label className={styles.field}>
            Algorithm
            <select name="digest-algorithm" className={styles.select} value={digest.algorithm} onChange={(event) => onChange({ ...digest, algorithm: event.target.value as DigestAlgorithm })}>
              {DIGEST_ALGORITHMS.map((algorithm) => (
                <option key={algorithm} value={algorithm} translate="no">
                  {algorithm}
                </option>
              ))}
            </select>
          </label>
          <label className={styles.field}>
            qop
            <select name="digest-qop" className={styles.select} value={digest.qop} onChange={(event) => onChange({ ...digest, qop: event.target.value as DigestQop })}>
              <option value="">None</option>
              <option value="auth">auth</option>
              <option value="auth-int">auth-int</option>
            </select>
          </label>
        </div>
        <div className={styles.row}>
          {field('Nonce count', 'nonceCount', '00000001…')}
          {field('Client nonce', 'clientNonce', 'Random when empty…')}
        </div>
        {field('Opaque', 'opaque')}
      </details>
    </div>
  )
}
