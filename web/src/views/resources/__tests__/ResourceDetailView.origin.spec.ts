import { describe, expect, it, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import type { ResourceOrigin } from '@/types'

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: vi.fn(), replace: vi.fn(), resolve: () => ({ href: '#' }) }),
  useRoute: () => ({
    query: {},
    params: { id: 'r1' },
    path: '/resources/r1',
    name: 'ResourceDetail',
  }),
  useLink: () => ({ href: { value: '#' }, navigate: vi.fn(), isActive: { value: false } }),
  RouterLink: { template: '<a data-test="link"><slot /></a>' },
}))

vi.mock('@/composables/useConfirm', () => ({ useConfirm: () => vi.fn() }))

const baseResource = {
  id: 'r1',
  name: 'primary-db',
  type: 'protocol',
  status: 'up',
  target: 'postgres://db.acme.com:5432/app',
  interval: 60,
  last_checked: new Date().toISOString(),
}

const loadResourceMock = vi.fn()

vi.mock('@/stores/resourceStore', () => ({
  useResourceStore: () => ({
    loadResource: loadResourceMock,
    loadResourceWithResponseTimes: loadResourceMock,
    removeResource: vi.fn().mockResolvedValue(true),
    pauseMonitoring: vi.fn().mockResolvedValue(true),
    resumeMonitoring: vi.fn().mockResolvedValue(true),
  }),
}))

vi.mock('@/services/activityService', () => ({ fetchActivities: () => Promise.resolve([]) }))
vi.mock('@/services/resourceService', () => ({
  fetchUptimeStats: () => Promise.resolve({ resource_id: 'r1', stats: [] }),
}))
vi.mock('@/components/incidents/IncidentsListBody.vue', () => ({
  default: { name: 'IncidentsListBody', template: '<div />', props: ['filter'] },
}))
vi.mock('@/components/resources/ResourceModal.vue', () => ({ default: { template: '<div />' } }))
vi.mock('@/components/ResponseTimeChart.vue', () => ({ default: { template: '<div />' } }))
vi.mock('@/components/hosts/MonitorHostPanel.vue', () => ({
  default: { name: 'MonitorHostPanel', template: '<div />', props: ['hostId', 'monitorId'] },
}))

import ResourceDetailView from '../ResourceDetailView.vue'

const stubs = {
  UButton: { template: '<button><slot /></button>' },
  UIcon: { template: '<span />' },
  UBadge: { template: '<span><slot /></span>' },
  RouterLink: { template: '<a data-test="link"><slot /></a>' },
}

async function buildWith(origin: ResourceOrigin | null | undefined) {
  loadResourceMock.mockResolvedValue(
    origin === undefined ? { ...baseResource } : { ...baseResource, origin },
  )
  setActivePinia(createPinia())
  const w = mount(ResourceDetailView, { global: { stubs } })
  await flushPromises()
  return w
}

beforeEach(() => {
  loadResourceMock.mockReset()
})

describe('ResourceDetailView cloud origin (spec 100)', () => {
  it('shows where an imported monitor came from, with a link to the connection', async () => {
    const w = await buildWith({
      provider: 'cloudflare',
      connection_name: 'cf-test',
      connection_id: 'c1',
      imported_at: '2026-12-10T06:00:00Z',
    })
    const el = w.get('[data-testid="monitor-origin"]')
    expect(el.text()).toContain('Imported from Cloudflare')
    expect(el.text()).toContain('cf-test')
    expect(el.find('[data-test="link"]').exists()).toBe(true)
  })

  it('keeps the origin but drops the link once the connection is removed', async () => {
    const w = await buildWith({
      provider: 'cloudflare',
      connection_name: 'cf-test',
      imported_at: '2026-12-10T06:00:00Z',
    })
    const el = w.get('[data-testid="monitor-origin"]')
    expect(el.text()).toContain('cf-test')
    expect(el.text()).toContain('The connection was removed.')
    expect(el.find('[data-test="link"]').exists()).toBe(false)
  })

  it('renders nothing for a monitor that was not imported', async () => {
    expect((await buildWith(null)).find('[data-testid="monitor-origin"]').exists()).toBe(false)
    expect((await buildWith(undefined)).find('[data-testid="monitor-origin"]').exists()).toBe(false)
  })
})
