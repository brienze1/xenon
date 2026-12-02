import type { OAuth2Auth, OAuth2Param, OAuth2ParamTarget } from '@/platform/mappers/request'
import { Button } from '@/shared/ui/button/Button'
import { IconButton } from '@/shared/ui/icon-button/IconButton'
import { SingleLineEditor } from '@/shared/ui/single-line-editor/SingleLineEditor'
import type { AuthFieldVariables } from '@/features/auth/model'
import styles from './AuthForm.module.css'

type OAuth2ParamList = 'authRequestParams' | 'tokenRequestParams' | 'refreshRequestParams'

interface OAuth2ParamsProps {
  label: string
  /** The list these rows are in, for their inspection names (`auth.oauth2.<list>.<index>.key`). */
  list: OAuth2ParamList & keyof OAuth2Auth
  variables?: AuthFieldVariables
  params: OAuth2Param[]
  targets: OAuth2ParamTarget[]
  onChange: (params: OAuth2Param[]) => void
}

const TARGET_LABELS: Record<OAuth2ParamTarget, string> = { request_url: 'URL', request_body: 'Request body', request_header: 'Header' }

export function OAuth2Params({ label, list, params, targets, variables, onChange }: OAuth2ParamsProps) {
  const update = (index: number, change: Partial<OAuth2Param>) => onChange(params.map((param, at) => (at === index ? { ...param, ...change } : param)))
  return (
    <fieldset className={styles.params}>
      <legend>{label}</legend>
      {params.map((param, index) => (
        <div key={index} className={styles.paramRow}>
          <input
            type="checkbox"
            aria-label={`Enable ${label} row ${index + 1}`}
            checked={param.enabled}
            onChange={(event) => update(index, { enabled: event.target.checked })}
          />
          <SingleLineEditor
            label={`${label} key ${index + 1}`}
            value={param.key}
            decorations={variables?.decorationsOf(`auth.oauth2.${list}.${index}.key`)}
            completionSource={variables?.completionSource}
            className={styles.editor}
            onChange={(key) => update(index, { key })}
          />
          <SingleLineEditor
            label={`${label} value ${index + 1}`}
            value={param.value}
            decorations={variables?.decorationsOf(`auth.oauth2.${list}.${index}.value`)}
            completionSource={variables?.completionSource}
            className={styles.editor}
            onChange={(value) => update(index, { value })}
          />
          <select
            aria-label={`${label} send as ${index + 1}`}
            className={styles.select}
            value={param.sendAs}
            onChange={(event) => update(index, { sendAs: event.target.value as OAuth2ParamTarget })}
          >
            {targets.map((target) => (
              <option key={target} value={target}>
                {TARGET_LABELS[target]}
              </option>
            ))}
          </select>
          <IconButton label={`Remove ${label} row ${index + 1}`} onClick={() => onChange(params.filter((_, at) => at !== index))}>
            ×
          </IconButton>
        </div>
      ))}
      <Button size="sm" variant="ghost" onClick={() => onChange([...params, { key: '', value: '', enabled: true, sendAs: targets[0] ?? 'request_body' }])}>
        Add Parameter
      </Button>
    </fieldset>
  )
}
