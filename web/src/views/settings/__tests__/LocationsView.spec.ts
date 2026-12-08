import { describe, expect, it, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const listMock = vi.fn()
const createMock = vi.fn()
const deleteMock = vi.fn()
const updateMock = vi.fn()
vi.mock('@/services/locations', () => ({
  listLocations: (...a: unknown[]) => listMock(...a),
  createLocation: (...a: unknown[]) => createMock(...a),
  deleteLocation: (...a: unknown[]) => deleteMock(...a),
  updateLocation: (...a: unknown[]) => updateMock(...a),
  rotateLocationCredential: vi.fn(),
}))
const confirmMock = vi.fn()
vi.mock('@/composables/useConfirm', () => ({ useConfirm: (o: unknown) => confirmMock(o) }))

import LocationsView from '../LocationsView.vue'

const stubs = {
  UButton: { template: '<button><slot /></button>' },
  UEmpty: { props: ['title'], template: '<div data-testid="empty">{{ title }}</div>' },
  UTable: { props: ['data'], template: '<div data-testid="table">{{ data.length }}</div>' },
  USkeleton: true,
  UModal: { template: '<div><slot name="body" /></div>' },
  LocationNameModal: true,
  LocationCredentialReveal: {
    props: ['credential'],
    template: '<i data-testid="reveal">{{ credential }}</i>',
  },
}

type Vm = {
  reveal: { name: string; credential: string } | null
  onNameSubmit: (n: string) => Promise<void>
  onDelete: (l: { id: string; name: string }) => Promise<void>
  toggleActive: (l: { id: string; is_active: boolean }) => Promise<void>
  columns: { id: string }[]
}

beforeEach(() => {
  for (const m of [listMock, createMock, deleteMock, updateMock, confirmMock]) m.mockReset()
  listMock.mockResolvedValue([])
})

describe('LocationsView', () => {
  it('shows the empty state', async () => {
    const w = mount(LocationsView, { global: { stubs } })
    await flushPromises()
    expect(w.text()).toContain('No probe locations yet')
  })

  it('create reveals the credential once', async () => {
    createMock.mockResolvedValue({ location: { id: 'l1', name: 'Paris' }, credential: 'sek' })
    const w = mount(LocationsView, { global: { stubs } })
    await flushPromises()
    await (w.vm as unknown as Vm).onNameSubmit('Paris')
    expect(createMock).toHaveBeenCalledWith({ name: 'Paris' })
    expect((w.vm as unknown as Vm).reveal?.credential).toBe('sek')
  })

  it('delete asks for confirmation mentioning the main instance fallback', async () => {
    confirmMock.mockResolvedValue(true)
    const w = mount(LocationsView, { global: { stubs } })
    await flushPromises()
    await (w.vm as unknown as Vm).onDelete({ id: 'l1', name: 'Paris' })
    expect(confirmMock.mock.calls[0]![0].body).toContain('main instance')
    expect(deleteMock).toHaveBeenCalledWith('l1')
  })

  it('does not delete when declined', async () => {
    confirmMock.mockResolvedValue(false)
    const w = mount(LocationsView, { global: { stubs } })
    await flushPromises()
    await (w.vm as unknown as Vm).onDelete({ id: 'l1', name: 'Paris' })
    expect(deleteMock).not.toHaveBeenCalled()
  })

  it('enable/disable patches is_active', async () => {
    const w = mount(LocationsView, { global: { stubs } })
    await flushPromises()
    await (w.vm as unknown as Vm).toggleActive({ id: 'l1', is_active: true })
    expect(updateMock).toHaveBeenCalledWith('l1', { is_active: false })
  })
})
