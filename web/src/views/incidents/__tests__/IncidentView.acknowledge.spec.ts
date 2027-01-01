import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { ConflictError } from '@/core/errors'

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: vi.fn() }),
  useRoute: () => ({ params: { id: 'i1' } }),
}))

const toastAdd = vi.fn()
vi.mock('@nuxt/ui/composables/useToast', () => ({ useToast: () => ({ add: toastAdd }) }))

const getIncidentById = vi.fn()
vi.mock('@/stores/incidentStore', () => ({ useIncidentStore: () => ({ getIncidentById }) }))

const acknowledge = vi.fn()
vi.mock('@/services/incidentService', () => ({ acknowledge: (id: string) => acknowledge(id) }))

import IncidentView from '../IncidentView.vue'

const open = { id: 'i1', resource_id: 'r1', event_steps: [] }
const acked = { ...open, acknowledgement: { at: '2027-01-01T02:07:00Z', via: 'session' } }
const resolved = { ...open, resolved_at: '2027-01-01T02:06:00Z' }

async function build() {
  const w = mount(IncidentView, {
    shallow: true,
    global: { stubs: { UEmpty: true } },
  })
  await flushPromises()
  return w
}
const header = (w: Awaited<ReturnType<typeof build>>) => w.findComponent({ name: 'IncidentHeader' })

beforeEach(() => {
  vi.clearAllMocks()
  getIncidentById.mockResolvedValue(open)
})

describe('IncidentView acknowledge', () => {
  it('is busy during the request, then shows the returned incident', async () => {
    let done: (v: unknown) => void = () => {}
    acknowledge.mockReturnValue(new Promise((r) => (done = r)))
    const w = await build()

    header(w).vm.$emit('action', { kind: 'acknowledge' })
    await flushPromises()
    expect(acknowledge).toHaveBeenCalledWith('i1')
    expect(header(w).props('acknowledging')).toBe(true)

    done(acked)
    await flushPromises()
    expect(header(w).props('acknowledging')).toBe(false)
    expect(header(w).props('incident')).toEqual(acked)
  })

  it('reloads and says it is already resolved on 409', async () => {
    acknowledge.mockRejectedValue(new ConflictError('resolved'))
    const w = await build()
    getIncidentById.mockResolvedValue(resolved)

    header(w).vm.$emit('action', { kind: 'acknowledge' })
    await flushPromises()
    expect(header(w).props('incident')).toEqual(resolved)
    expect(toastAdd.mock.calls[0]?.[0].title).toContain('already resolved')
  })

  it('shows the escalation panel only when there is an escalation', async () => {
    expect((await build()).findComponent({ name: 'EscalationPanel' }).exists()).toBe(false)
    getIncidentById.mockResolvedValue({ ...open, escalation: { state: 'waiting' } })
    expect((await build()).findComponent({ name: 'EscalationPanel' }).exists()).toBe(true)
  })
})
