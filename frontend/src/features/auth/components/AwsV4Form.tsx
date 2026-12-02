import type { AwsV4Auth } from '@/platform/mappers/request'
import type { AuthFieldVariables } from '@/features/auth/model'
import styles from './AuthForm.module.css'
import { AuthTextField } from './AuthTextField'

interface AwsV4FormProps {
  awsv4: AwsV4Auth
  variables?: AuthFieldVariables
  onChange: (awsv4: AwsV4Auth) => void
}

export function AwsV4Form({ awsv4, variables, onChange }: AwsV4FormProps) {
  const text = (key: 'accessKey' | 'secretKey' | 'sessionToken' | 'region' | 'service') => (value: string) => onChange({ ...awsv4, [key]: value })
  return (
    <div className={styles.form}>
      <div className={styles.row}>
        <AuthTextField label="Access key" field="auth.awsv4.accessKey" value={awsv4.accessKey} placeholder="{{aws_access_key}}…" variables={variables} onChange={text('accessKey')} />
        <AuthTextField label="Secret key" field="auth.awsv4.secretKey" value={awsv4.secretKey} placeholder="{{aws_secret_key}}…" secret variables={variables} onChange={text('secretKey')} />
      </div>
      <label className={styles.check}>
        <input type="checkbox" name="awsv4-query" checked={awsv4.addAuthDataToQuery} onChange={(event) => onChange({ ...awsv4, addAuthDataToQuery: event.target.checked })} />
        Add auth data to the query (presigned URL)
      </label>
      <details className={styles.advanced}>
        <summary>Advanced</summary>
        <div className={styles.row}>
          <AuthTextField label="AWS region" field="auth.awsv4.region" value={awsv4.region} placeholder="us-east-1…" variables={variables} onChange={text('region')} />
          <AuthTextField label="Service name" field="auth.awsv4.service" value={awsv4.service} placeholder="execute-api…" variables={variables} onChange={text('service')} />
        </div>
        <AuthTextField label="Session token" field="auth.awsv4.sessionToken" value={awsv4.sessionToken} secret variables={variables} onChange={text('sessionToken')} />
      </details>
      <p className={styles.note}>The request is signed last, after every header is set. Form-data bodies are signed as an empty payload, as in Postman.</p>
    </div>
  )
}
