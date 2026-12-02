import { useCallback } from 'react'
import { AuthEditor } from '@/features/auth/components/AuthEditor'
import type { ItemAuthSlot } from '@/features/item-settings/model'
import { useItemSettingsStore } from '@/features/item-settings/store'
import { VariableCard } from '@/features/request-builder/components/VariableCard'
import { DecorationCardContext, type RenderDecorationCard } from '@/shared/ui/code-editor/decoration-card-context'
import { useItemVariableEditing } from './use-item-variable-editing'

interface ItemAuthProps {
  slot: ItemAuthSlot
}

interface ItemVariableCardProps {
  itemId: string
  name: string
  close: () => void
}

/** The variable card of a collection or folder's auth: fed by the item's inspection, which it refreshes after a change. */
function ItemVariableCard({ itemId, name, close }: ItemVariableCardProps) {
  const inspection = useItemSettingsStore((state) => state.items[itemId]?.inspection ?? null)
  const inspect = useItemSettingsStore((state) => state.inspect)
  const onChanged = useCallback(() => inspect(itemId), [inspect, itemId])
  return <VariableCard name={name} close={close} inspection={inspection} onChanged={onChanged} showRequestLink={false} />
}

/**
 * The auth of a collection or folder in its tab, highlighting and completing `{{variables}}` from the item and the
 * collections above it; tokens obtained here are shared by the requests that inherit it.
 */
export function ItemAuth({ slot }: ItemAuthProps) {
  const variables = useItemVariableEditing(slot.itemId)
  const renderCard = useCallback<RenderDecorationCard>((name, close) => <ItemVariableCard itemId={slot.itemId} name={name} close={close} />, [slot.itemId])
  return (
    <DecorationCardContext value={renderCard}>
      <AuthEditor auth={slot.auth} ownerId={slot.itemId} kind={slot.kind} variables={variables} onChange={slot.onChange} />
    </DecorationCardContext>
  )
}
