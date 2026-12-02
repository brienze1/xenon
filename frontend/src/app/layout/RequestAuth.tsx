import { useMemo } from 'react'
import type { AuthFieldVariables } from '@/features/auth/model'
import { AuthEditor } from '@/features/auth/components/AuthEditor'
import { useVariableEditing } from '@/features/request-builder/hooks/use-variable-editing'
import { useRequestBuilderStore } from '@/features/request-builder/store'
import { aliasAuthOwner } from '@/platform/mappers/request'

interface RequestAuthProps {
  tabId: string
}

/**
 * The request's Authorization tab: the auth editor on the request builder's draft, highlighting and completing
 * `{{variables}}` like the URL bar; an unsaved request owns its token by tab, and an alias on screen owns its own token.
 */
export function RequestAuth({ tabId }: RequestAuthProps) {
  const auth = useRequestBuilderStore((state) => state.tabs[tabId]?.draft.auth)
  const requestId = useRequestBuilderStore((state) => state.tabs[tabId]?.draft.id ?? '')
  const aliasId = useRequestBuilderStore((state) => state.tabs[tabId]?.aliasId ?? null)
  const updateAuth = useRequestBuilderStore((state) => state.updateAuth)
  const { decorationsOf, completionSource } = useVariableEditing(tabId)
  const variables = useMemo<AuthFieldVariables>(() => ({ decorationsOf, completionSource }), [decorationsOf, completionSource])
  if (!auth) {
    return null
  }
  const ownerId = requestId && aliasId ? aliasAuthOwner(requestId, aliasId) : requestId || tabId
  return <AuthEditor auth={auth} ownerId={ownerId} kind="request" variables={variables} onChange={(next) => updateAuth(tabId, next)} />
}
