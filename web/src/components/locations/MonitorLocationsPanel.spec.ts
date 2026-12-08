import { describe, expect, it, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const listMock = vi.fn()
const getMock = vi.fn()
const setMock = vi.fn()
vi.mock('@/services/locations', async (orig) => ({
  ...(await orig<typeof import('@/services/locations')>()),
  listLocations: (...a: unknown[]) => listMock(...a),
  getMonitorLocations: (...a: unknown[]) => getMock(...a),
  setMonitorLocations: (...a: unknown[]) => setMock(...a),
}))

import MonitorLocationsPanel from './MonitorLocationsPanel.vue'

const stubs = {
  UAlert: { props: ['title'], template: '<div role="alert">{{ title }}</div>' },
  UBadge: { template: '<span data-badge><slot /></span>' },
  USkeleton: true,
  UCheckbox: { props: ['modelValue', 'label'], template: '<label>{{ label }}</label>' },
  USwitch: { props: ['modelValue', 'label'], template: '<span data-switch>{{ label }}</span>' },
  USelect: true,
  UFormField: { template: '<div><slot /></div>' },
  UButton: { template: '<button><slot /></button>' },
}

type Vm = {
  selected: Record<string, boolean>
  required: number
  requiredAuto: boolean
  errors: Record<string, string>
  toggle: (id: string, v: boolean) => void
  setRequired: (n: number) => void
  save: () => Promise<void>
}

const status = (over = {}) => ({
  locations: [
    {
      id: 'main',
      name: 'Main instance',
      state: 'online',
      allow_credentials: false,
      last_result: { status: 'up', response_time_ms: 12 },
    },
    {
      id: 'p1',
      name: 'Paris',
      state: 'online',
      allow_credentials: false,
      last_result: { status: 'silent' },
    },
  ],
  required: 2,
  required_explicit: false,
  checks_impaired: false,
  not_checked: false,
  ...over,
})

beforeEach(() => {
  listMock.mockReset().mockResolvedValue([{ id: 'p1', name: 'Paris', is_active: true }])
  getMock.mockReset()
  setMock.mockReset()
})

const mountIt = async (props = {}) => {
  const w = mount(MonitorLocationsPanel, {
    props: { monitorId: 'm1', ...props },
    global: { stubs },
  })
  await flushPromises()
  return w
}

describe('MonitorLocationsPanel', () => {
  it('shows silent as a neutral "Not reporting" badge', async () => {
    getMock.mockResolvedValue(status())
    const w = await mountIt()
    expect(w.get('[data-testid="result-p1"]').text()).toContain('Not reporting')
  })

  it('shows the impaired alert', async () => {
    getMock.mockResolvedValue(status({ checks_impaired: true }))
    const w = await mountIt()
    expect(w.get('[data-testid="alert-impaired"]').text()).toContain(
      'Checks impaired: a location is not reporting',
    )
  })

  it('shows "Not being checked" when not_checked', async () => {
    getMock.mockResolvedValue(status({ not_checked: true }))
    const w = await mountIt()
    expect(w.get('[data-testid="alert-not-checked"]').text()).toContain('Not being checked')
  })

  it('shows the credentials toggle only when the monitor has credentials', async () => {
    getMock.mockResolvedValue(status())
    expect((await mountIt()).find('[data-testid="creds-main"]').exists()).toBe(false)
    const w2 = await mountIt({ hasCredentials: true })
    expect(w2.find('[data-testid="creds-main"]').exists()).toBe(true)
  })

  it('keeps the majority default and omits required on save', async () => {
    getMock.mockResolvedValue(status())
    setMock.mockResolvedValue(status())
    const w = await mountIt()
    const vm = w.vm as unknown as Vm
    vm.toggle('p1', false)
    expect(vm.required).toBe(1)
    vm.toggle('p1', true)
    expect(vm.required).toBe(2)
    await vm.save()
    expect(setMock).toHaveBeenCalledWith('m1', {
      locations: [
        { id: 'main', allow_credentials: false },
        { id: 'p1', allow_credentials: false },
      ],
      required: undefined,
    })
  })

  it('blocks saving with no location selected', async () => {
    getMock.mockResolvedValue(status())
    const w = await mountIt()
    const vm = w.vm as unknown as Vm
    vm.toggle('main', false)
    vm.toggle('p1', false)
    await vm.save()
    expect(setMock).not.toHaveBeenCalled()
    expect(vm.errors.locations).toBeTruthy()
  })
})
