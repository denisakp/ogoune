import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import ConnectionList from './ConnectionList.vue'
import type { CloudConnection } from '@/types/cloud'

const stubs = {
  UBadge: { name: 'UBadge', template: '<span><slot /></span>' },
  Tooltip: { name: 'Tooltip', props: ['text'], template: '<div :data-tip="text"><slot /></div>' },
  UButton: { name: 'UButton', template: '<button @click="$emit(\'click\')"><slot /></button>' },
}
const conn = (o: Partial<CloudConnection>): CloudConnection => ({
  id: 'c1',
  provider: 'cloudflare',
  name: 'prod',
  status: 'connected',
  read_only_verified: true,
  created_at: '2026-01-01T00:00:00Z',
  ...o,
})

describe('ConnectionList', () => {
  it.each([
    ['invalid_token', 'Token rejected: create a new token and rotate it'],
    ['insufficient_permission', 'Token lacks a permission: check the required permissions'],
    ['rate_limited', 'Provider asked to slow down: retry later'],
    ['unreachable', 'Provider could not be reached'],
  ])('shows the %s message', (reason, text) => {
    const w = mount(ConnectionList, {
      props: { connections: [conn({ status: 'needs_attention', status_reason: reason as never })] },
      global: { stubs },
    })
    expect(w.get('[data-testid="cloud-status"]').text()).toBe('Needs attention')
    expect(w.get('[data-testid="cloud-reason"]').text()).toBe(text)
  })

  it('shows connected without reason and no read-only badge when verified', () => {
    const w = mount(ConnectionList, { props: { connections: [conn({})] }, global: { stubs } })
    expect(w.get('[data-testid="cloud-status"]').text()).toBe('Connected')
    expect(w.find('[data-testid="cloud-reason"]').exists()).toBe(false)
    expect(w.find('[data-testid="cloud-readonly"]').exists()).toBe(false)
  })

  it('shows the read-only-not-confirmed badge with its tooltip', () => {
    const w = mount(ConnectionList, {
      props: { connections: [conn({ read_only_verified: false })] },
      global: { stubs },
    })
    expect(w.get('[data-testid="cloud-readonly"]').text()).toBe('Read-only not confirmed')
    expect(w.get('[data-tip]').attributes('data-tip')).toBe(
      'Add the optional API Tokens Read permission so Ogoune can confirm it',
    )
  })

  it('emits actions and shows the test message', async () => {
    const c = conn({})
    const w = mount(ConnectionList, {
      props: { connections: [c], testMessages: { c1: 'Token OK' } },
      global: { stubs },
    })
    expect(w.get('[data-testid="cloud-test-result"]').text()).toBe('Token OK')
    await w.get('[data-testid="act-discover"]').trigger('click')
    await w.get('[data-testid="act-remove"]').trigger('click')
    expect(w.emitted('discover')![0]).toEqual([c])
    expect(w.emitted('remove')![0]).toEqual([c])
  })
})
