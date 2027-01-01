import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import NotificationsPanel from './NotificationsPanel.vue'
import type { IncidentEventStep } from '@/types'

const stubs = {
  UIcon: { template: '<span />' },
  Badge: { template: '<span data-testid="badge"><slot /></span>' },
}

let written = 0
function mkEvent(step: string, message?: string): IncidentEventStep {
  return {
    id: `e-${String(++written).padStart(4, '0')}`,
    incident_id: 'i1',
    step,
    message,
    created_at: new Date().toISOString(),
    updated_at: new Date().toISOString(),
  } as unknown as IncidentEventStep
}

describe('NotificationsPanel', () => {
  it('renders alert_sent events with a Sent badge', () => {
    const w = mount(NotificationsPanel, {
      global: { stubs },
      props: {
        events: [mkEvent('alert_sent', 'Slack channel #ops'), mkEvent('alert_sent', 'Email')],
      },
    })
    expect(w.text()).toContain('Slack channel #ops')
    expect(w.text()).toContain('Sent')
  })

  it('filters out non-alert events', () => {
    const w = mount(NotificationsPanel, {
      global: { stubs },
      props: {
        events: [
          mkEvent('detected', 'Down'),
          mkEvent('alert_sent', 'Notif #1'),
          mkEvent('resolved', 'OK'),
        ],
      },
    })
    expect(w.text()).toContain('Notif #1')
    expect(w.text()).not.toContain('Down')
    expect(w.text()).not.toContain('OK')
  })

  it('empty state when no alert_sent events', () => {
    const w = mount(NotificationsPanel, {
      global: { stubs },
      props: { events: [mkEvent('detected')] },
    })
    expect(w.text()).toContain('No notifications were dispatched')
  })

  it('lists usual alerts, steps and recoveries, with failures as failed', () => {
    const w = mount(NotificationsPanel, {
      global: { stubs },
      props: {
        events: [
          mkEvent('resource_down_alert', 'Down notification sent via slack (Ops): HTTP 500'),
          mkEvent('escalation_step', 'Escalation step 2/3 (Payments) failed via smtp (Lead): no'),
          mkEvent('resource_up_alert', 'Up notification failed: timeout via slack (Ops): HTTP 500'),
          mkEvent('reminder', 'Reminder notification sent via slack (Ops)'),
          mkEvent('reminder', 'Reminder notification failed: timeout via webhook (Hook)'),
        ],
      },
    })
    expect(w.findAll('[data-testid="badge"]').map((b) => b.text())).toEqual([
      'Sent',
      'Failed',
      'Failed',
      'Sent',
      'Failed',
    ])
  })

  it('leaves out entries that sent nothing', () => {
    const w = mount(NotificationsPanel, {
      global: { stubs },
      props: {
        events: [
          mkEvent('resource_down_alert', 'Reminder anchor written'),
          mkEvent('escalation_step', 'Escalation step 1/3 (P) skipped: slack (Ops) is disabled'),
        ],
      },
    })
    expect(w.findAll('[data-testid="notification"]')).toHaveLength(0)
  })
})
