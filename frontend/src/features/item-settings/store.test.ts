import { beforeEach, describe, expect, it, vi } from 'vitest'
import { AppError } from '@/platform/errors'
import { emptyAuth } from '@/platform/mappers/request'
import type { VariableInspection } from '@/platform/mappers/inspection'
import type { ItemSettings } from '@/platform/mappers/tree'

vi.mock('@/platform/services/tree', () => ({ getTree: vi.fn(), searchTree: vi.fn(), getItemSettings: vi.fn(), saveItemSettings: vi.fn() }))
vi.mock('@/platform/services/requests', () => ({ parseBulk: vi.fn(), formatBulk: vi.fn() }))
vi.mock('@/platform/services/workspaces', () => ({ listWorkspaces: vi.fn(), createWorkspace: vi.fn(), activateWorkspace: vi.fn() }))
vi.mock('@/platform/services/variables', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/platform/services/variables')>()),
  inspectItemVariables: vi.fn(),
  suggestItemVariables: vi.fn(),
}))

const tree = await import('@/platform/services/tree')
const requests = await import('@/platform/services/requests')
const variables = await import('@/platform/services/variables')
const { INSPECT_DELAY_MS } = await import('@/features/request-builder/store')
const { useWorkspacesStore } = await import('@/features/workspaces/store')
const { isItemDirty, useItemSettingsStore } = await import('./store')

const billing: ItemSettings = {
  id: 'c1',
  kind: 'collection',
  name: 'Billing',
  description: 'Billing API',
  auth: { ...emptyAuth(), type: 'inherit' },
  headers: [{ id: 'h1', key: 'X-Team', value: 'payments', description: '', enabled: true }],
  scripts: { preRequest: '', postResponse: '', disabled: [] },
  inheritScripts: null,
}

const INSPECTION: VariableInspection = {
  references: [{ field: 'auth.bearer.token', name: 'team_token', start: 0, end: 14, status: 'resolved', scope: 'collection', displayValue: 't-1', secret: false }],
  variables: [],
  scopes: { collection: 'collection:c1' },
}

function store() {
  return useItemSettingsStore.getState()
}

describe('item settings store', () => {
  beforeEach(() => {
    vi.resetAllMocks()
    store().reset()
    useWorkspacesStore.setState({ activeLocalId: 'ws' })
    vi.mocked(tree.getItemSettings).mockResolvedValue(billing)
    vi.mocked(tree.saveItemSettings).mockImplementation(async (_localId, settings) => settings)
    vi.mocked(variables.inspectItemVariables).mockResolvedValue(INSPECTION)
  })

  it('loads an item once and keeps its edits as a dirty draft', async () => {
    await store().open('c1')
    await store().open('c1')
    expect(tree.getItemSettings).toHaveBeenCalledTimes(1)
    expect(store().items.c1).toMatchObject({ status: 'ready', base: billing, draft: billing, dirty: false, section: 'overview' })
    store().edit('c1', { description: 'Edited' })
    expect(isItemDirty(store(), 'c1')).toBe(true)
    expect(store().items.c1?.base?.description).toBe('Billing API')
  })

  it('saves the draft and takes what was written as the new base', async () => {
    await store().open('c1')
    store().edit('c1', { description: 'Edited' })
    await expect(store().save('c1')).resolves.toEqual({ ok: true, value: true })
    expect(tree.saveItemSettings).toHaveBeenCalledWith('ws', expect.objectContaining({ description: 'Edited' }))
    expect(store().items.c1).toMatchObject({ dirty: false, saving: false, base: { description: 'Edited' } })
    await expect(store().save('c1')).resolves.toEqual({ ok: true, value: true })
    expect(tree.saveItemSettings).toHaveBeenCalledTimes(1)
    await expect(store().save('unknown')).resolves.toEqual({ ok: true, value: false })
  })

  it('keeps the edits and shows why saving failed', async () => {
    await store().open('c1')
    store().edit('c1', { description: 'Edited' })
    vi.mocked(tree.saveItemSettings).mockRejectedValue(new AppError('TRE-05500', 'The folder is read-only'))
    const saved = await store().save('c1')
    expect(saved).toMatchObject({ ok: false, error: { code: 'TRE-05500' } })
    expect(store().items.c1).toMatchObject({ dirty: true, saving: false, failure: { error: { code: 'TRE-05500' } } })
  })

  it('switches the headers to bulk text and back, saving the bulk text as headers', async () => {
    await store().open('c1')
    vi.mocked(requests.formatBulk).mockResolvedValue('X-Team:payments')
    await store().setBulk('c1', true)
    expect(store().items.c1?.bulkText).toBe('X-Team:payments')
    store().editBulkText('c1', 'X-Team:billing')
    const parsed = [{ id: 'h2', key: 'X-Team', value: 'billing', description: '', enabled: true }]
    vi.mocked(requests.parseBulk).mockResolvedValue(parsed)
    await store().save('c1')
    expect(tree.saveItemSettings).toHaveBeenCalledWith('ws', expect.objectContaining({ headers: parsed }))
    await store().setBulk('c1', false)
    expect(store().items.c1).toMatchObject({ bulkText: null, draft: { headers: parsed } })
  })

  it('shows bulk text that does not parse', async () => {
    await store().open('c1')
    vi.mocked(requests.formatBulk).mockResolvedValue('')
    await store().setBulk('c1', true)
    vi.mocked(requests.parseBulk).mockRejectedValue(new AppError('REQ-01400', 'Line 1 has no colon'))
    await store().setBulk('c1', false)
    expect(store().items.c1).toMatchObject({ bulkText: '', failure: { error: { code: 'REQ-01400' }, nextStep: expect.stringContaining('key:value') } })
  })

  it('takes a disk change when clean, and flags it as stale when there are unsaved edits', async () => {
    await store().open('c1')
    vi.mocked(tree.getItemSettings).mockResolvedValue({ ...billing, description: 'From disk' })
    await store().refreshAll()
    expect(store().items.c1).toMatchObject({ draft: { description: 'From disk' }, stale: false })
    store().edit('c1', { description: 'Mine' })
    vi.mocked(tree.getItemSettings).mockResolvedValue({ ...billing, description: 'Changed again', name: 'Billing API' })
    await store().refreshAll()
    expect(store().items.c1).toMatchObject({ draft: { description: 'Mine', name: 'Billing API' }, stale: true, dirty: true })
    store().discard('c1')
    expect(store().items.c1).toMatchObject({ draft: { description: 'Changed again' }, stale: false, dirty: false })
  })

  it('does not flag a rename as a conflict with unsaved edits', async () => {
    await store().open('c1')
    store().edit('c1', { description: 'Mine' })
    vi.mocked(tree.getItemSettings).mockResolvedValue({ ...billing, name: 'Payments' })
    await store().load('c1')
    expect(store().items.c1).toMatchObject({ stale: false, draft: { name: 'Payments', description: 'Mine' } })
  })

  it('edits the name as a draft without marking the settings dirty, and drops it again', async () => {
    await store().open('c1')
    store().editName('c1', 'Finance')
    expect(store().items.c1).toMatchObject({ base: { name: billing.name }, draft: { name: 'Finance' }, dirty: false })
    expect(isItemDirty(store(), 'c1')).toBe(false)
    store().editName('c1', billing.name)
    expect(store().items.c1?.draft?.name).toBe(billing.name)
    expect('adoptName' in store()).toBe(false)
  })

  it('keeps a pending name when the item reloads, and takes the loaded name otherwise', async () => {
    await store().open('c1')
    store().editName('c1', 'Mine')
    vi.mocked(tree.getItemSettings).mockResolvedValue({ ...billing, name: 'Payments' })
    await store().load('c1')
    expect(store().items.c1).toMatchObject({ base: { name: 'Payments' }, draft: { name: 'Mine' } })
    store().editName('c1', 'Payments')
    vi.mocked(tree.getItemSettings).mockResolvedValue({ ...billing, name: 'Finance' })
    await store().load('c1')
    expect(store().items.c1).toMatchObject({ base: { name: 'Finance' }, draft: { name: 'Finance' } })
  })

  it('saves the settings without the name', async () => {
    await store().open('c1')
    store().edit('c1', { description: 'Edited' })
    store().editName('c1', 'Finance')
    await store().save('c1')
    expect(tree.saveItemSettings).toHaveBeenCalledWith('ws', expect.objectContaining({ name: billing.name, description: 'Edited' }))
    expect(store().items.c1?.draft?.name).toBe('Finance')
  })

  it('shows a load failure and forgets an item once its tab closes', async () => {
    vi.mocked(tree.getItemSettings).mockRejectedValueOnce(new AppError('TRE-02404', 'The item does not exist'))
    await store().open('c1')
    expect(store().items.c1).toMatchObject({ status: 'ready', loadError: { code: 'TRE-02404' }, draft: null })
    await store().load('c1')
    expect(store().items.c1).toMatchObject({ loadError: null, draft: billing })
    store().setSection('c1', 'scripts')
    expect(store().items.c1?.section).toBe('scripts')
    store().drop('c1')
    expect(store().items.c1).toBeUndefined()
  })
  it('opens an item not tracked yet on the section asked for (Run… on a closed tab) and loads it once', async () => {
    store().setSection('c1', 'runner')
    expect(store().items.c1).toMatchObject({ status: 'loading', section: 'runner' })
    await vi.waitFor(() => expect(store().items.c1?.draft).toEqual(billing))
    await store().open('c1')
    expect(tree.getItemSettings).toHaveBeenCalledTimes(1)
    expect(store().items.c1?.section).toBe('runner')
  })

  describe('auth variables', () => {
    it('inspects the auth once the item is loaded', async () => {
      await store().open('c1')
      await vi.waitFor(() => expect(store().items.c1?.inspection).toEqual(INSPECTION))
      expect(variables.inspectItemVariables).toHaveBeenCalledWith('ws', 'c1', billing.auth)
    })

    it('inspects again after an auth edit settles, and not after other edits', async () => {
      await store().open('c1')
      await vi.waitFor(() => expect(variables.inspectItemVariables).toHaveBeenCalledTimes(1))
      vi.useFakeTimers()
      try {
        store().edit('c1', { description: 'Edited' })
        vi.advanceTimersByTime(INSPECT_DELAY_MS * 2)
        expect(variables.inspectItemVariables).toHaveBeenCalledTimes(1)
        const auth = { ...emptyAuth(), type: 'bearer' as const, bearer: { token: '{{te' } }
        store().edit('c1', { auth })
        store().edit('c1', { auth: { ...auth, bearer: { token: '{{team_token}}' } } })
        vi.advanceTimersByTime(INSPECT_DELAY_MS - 1)
        expect(variables.inspectItemVariables).toHaveBeenCalledTimes(1)
        vi.advanceTimersByTime(1)
        expect(variables.inspectItemVariables).toHaveBeenCalledTimes(2)
        expect(variables.inspectItemVariables).toHaveBeenLastCalledWith('ws', 'c1', { ...auth, bearer: { token: '{{team_token}}' } })
      } finally {
        vi.useRealTimers()
      }
    })

    it('drops an answer for an auth draft that changed meanwhile or another workspace', async () => {
      await store().open('c1')
      await vi.waitFor(() => expect(store().items.c1?.inspection).toEqual(INSPECTION))
      let answer: (inspection: VariableInspection) => void = () => undefined
      vi.mocked(variables.inspectItemVariables).mockImplementation(() => new Promise((resolve) => (answer = resolve)))
      const pending = store().inspect('c1')
      store().edit('c1', { auth: { ...emptyAuth(), type: 'none' } })
      answer({ ...INSPECTION, references: [] })
      await pending
      expect(store().items.c1?.inspection).toEqual(INSPECTION)
      const switched = store().inspect('c1')
      useWorkspacesStore.setState({ activeLocalId: 'other' })
      answer({ ...INSPECTION, references: [] })
      await switched
      expect(store().items.c1?.inspection).toEqual(INSPECTION)
    })

    it('refreshes every loaded item and suggests names for one', async () => {
      vi.mocked(tree.getItemSettings).mockImplementation(async (_localId, itemId) => ({ ...billing, id: itemId }))
      await store().open('c1')
      await store().open('f1')
      await vi.waitFor(() => expect(variables.inspectItemVariables).toHaveBeenCalledTimes(2))
      store().refreshInspections()
      await vi.waitFor(() => expect(variables.inspectItemVariables).toHaveBeenCalledTimes(4))
      const suggestion = { name: 'team_token', scope: 'collection' as const, description: '', secret: false, dynamic: false }
      vi.mocked(variables.suggestItemVariables).mockResolvedValue([suggestion])
      expect(await store().suggest('f1', 'te')).toEqual([suggestion])
      expect(variables.suggestItemVariables).toHaveBeenCalledWith('ws', 'f1', 'te')
    })
  })
})
