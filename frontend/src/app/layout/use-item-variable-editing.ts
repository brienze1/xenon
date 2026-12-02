import { useCallback, useEffect, useMemo, useRef } from 'react'
import type { AuthFieldVariables } from '@/features/auth/model'
import { useEnvironmentsStore } from '@/features/environments/store'
import { useItemSettingsStore } from '@/features/item-settings/store'
import { toCompletions, variableCompletionQuery } from '@/features/request-builder/lib/variable-completion'
import { decorationsByField } from '@/features/request-builder/lib/variable-decorations'
import type { CompletionSource, EditorDecoration } from '@/shared/ui/code-editor/editor-extensions'

const NO_DECORATIONS: readonly EditorDecoration[] = []

/** Feeds a collection or folder's auth fields like a request's: decorations from InspectItem, `{{` completion from SuggestItem. */
export function useItemVariableEditing(itemId: string): AuthFieldVariables {
  const inspection = useItemSettingsStore((state) => state.items[itemId]?.inspection ?? null)
  const suggest = useItemSettingsStore((state) => state.suggest)
  const environmentName = useEnvironmentsStore((state) => state.environments.find((environment) => environment.id === state.activeId)?.name ?? null)
  const environmentNameRef = useRef(environmentName)

  useEffect(() => {
    environmentNameRef.current = environmentName
  }, [environmentName])

  const byField = useMemo(() => decorationsByField(inspection, environmentName), [inspection, environmentName])

  const decorationsOf = useCallback((field: string) => byField.get(field) ?? NO_DECORATIONS, [byField])

  const completionSource = useCallback<CompletionSource>(
    async (text, position) => {
      const query = variableCompletionQuery(text, position)
      if (query === null) {
        return null
      }
      return toCompletions(query, await suggest(itemId, query.prefix), environmentNameRef.current)
    },
    [suggest, itemId],
  )

  return useMemo(() => ({ decorationsOf, completionSource }), [decorationsOf, completionSource])
}
