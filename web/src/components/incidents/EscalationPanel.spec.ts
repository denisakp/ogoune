import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import EscalationPanel from './EscalationPanel.vue'
import type { IncidentEscalation } from '@/types'

const stubs = {
  UIcon: { template: '<span />' },
  Badge: { template: '<span data-testid="badge"><slot /></span>' },
}

function build(escalation: Partial<IncidentEscalation> = {}) {
  return mount(EscalationPanel, {
    global: { stubs },
    props: {
      escalation: {
        policy_name: 'Payments',
        state: 'waiting',
        next_step: 2,
        total_steps: 3,
        next_due_at: '2027-01-01T02:15:00Z',
        deliveries: [],
        ...escalation,
      },
    },
  })
}

const row = (step: number, status: string, detail = '') => ({
  step,
  status,
  detail,
  channel_id: `c-${step}-${status}`,
  channel_name: `Ops ${status}`,
  channel_type: 'slack',
})

describe('EscalationPanel', () => {
  it('shows the policy, each step with its results and the next due time', () => {
    const w = build({ deliveries: [row(1, 'sent'), row(1, 'failed', 'dial timeout')] })
    expect(w.text()).toContain('Payments')
    expect(w.text()).toContain(new Date('2027-01-01T02:15:00Z').toLocaleString())
    expect(w.find('[data-testid="step-1"]').text()).toContain('Ops sent')
    expect(w.find('[data-testid="step-1"]').text()).toContain('dial timeout')
    expect(w.find('[data-testid="step-3"]').text()).toContain('Nothing sent')
    expect(w.findAll('[data-testid="badge"]').map((b) => b.text())).toEqual(['Sent', 'Failed'])
  })

  it('shows recovery messages apart', () => {
    const w = build({ deliveries: [row(0, 'skipped', 'not_alerted'), row(0, 'pending')] })
    const recovery = w.find('[data-testid="recovery"]')
    expect(recovery.text()).toContain('Recovery')
    expect(recovery.text()).toContain('never alerted')
    expect(w.find('[data-testid="step-1"]').text()).toContain('Nothing sent')
  })

  it.each(['disabled', 'deleted', 'resolved', 'acknowledged', 'interrupted', 'not_alerted'])(
    'phrases the %s detail code',
    (code) => {
      const text = build({ deliveries: [row(1, 'skipped', code)] })
        .find('[data-testid="step-1"] p')
        .text()
      expect(text).not.toBe(code)
      expect(text.endsWith('.')).toBe(true)
    },
  )

  it.each([
    ['maintenance', 'maintenance window'],
    ['flapping', 'flapping'],
  ])('says why it waits: %s', (hold_reason, text) => {
    const w = build({ state: 'held', hold_reason, next_due_at: undefined })
    expect(w.find('[data-testid="escalation-summary"]').text()).toContain(text)
  })

  it.each([
    ['resolved', 'was resolved'],
    ['acknowledged', 'was acknowledged'],
    ['completed', 'every step is done'],
    ['monitor_paused', 'monitor was paused or deleted'],
  ])('says why it ended: %s', (end_reason, text) => {
    const w = build({ state: 'ended', end_reason, next_step: 0 })
    expect(w.find('[data-testid="escalation-summary"]').text()).toContain(text)
  })
})
