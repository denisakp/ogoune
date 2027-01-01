import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import IncidentTimeline from './IncidentTimeline.vue'
import type { IncidentEventStep } from '@/types'

const stubs = { UIcon: { template: '<span />' } }

function mkEvent(step: string, secondsAgo: number, message?: string): IncidentEventStep {
  return {
    id: `e-${step}-${secondsAgo}`,
    incident_id: 'i1',
    step,
    message,
    created_at: new Date(Date.now() - secondsAgo * 1000).toISOString(),
    updated_at: new Date(Date.now() - secondsAgo * 1000).toISOString(),
  } as unknown as IncidentEventStep
}

describe('IncidentTimeline', () => {
  it.each(['detected', 'resource_down_alert', 'alert_sent', 'resource_up_alert', 'resolved'])(
    'renders %s step with the right data-step attribute',
    (step) => {
      const w = mount(IncidentTimeline, {
        global: { stubs },
        props: { events: [mkEvent(step, 60)] },
      })
      expect(w.find(`[data-step="${step}"]`).exists()).toBe(true)
    },
  )

  it('hides the reminder anchor, which is not an alert', () => {
    const events = [
      mkEvent('detected', 600),
      mkEvent('resource_down_alert', 300, 'Reminder anchor written'),
    ]
    const w = mount(IncidentTimeline, { global: { stubs }, props: { events } })
    expect(w.findAll('[data-step]').map((el) => el.attributes('data-step'))).toEqual(['detected'])
  })

  it('keeps the order of entries written within the same second', () => {
    const at = { created_at: '2027-01-01T14:04:24Z' }
    const events = [
      { ...mkEvent('escalation_ended', 0), ...at, id: '01MB8S0002' },
      { ...mkEvent('escalation_step', 0), ...at, id: '01MB8S0001' },
    ]
    const w = mount(IncidentTimeline, { global: { stubs }, props: { events } })
    expect(w.findAll('[data-step]').map((el) => el.attributes('data-step'))).toEqual([
      'escalation_step',
      'escalation_ended',
    ])
  })

  it('renders events oldest first regardless of input order', () => {
    const events = [mkEvent('resolved', 0), mkEvent('detected', 600), mkEvent('alert_sent', 300)]
    const w = mount(IncidentTimeline, { global: { stubs }, props: { events } })
    const steps = w.findAll('[data-step]').map((el) => el.attributes('data-step'))
    expect(steps).toEqual(['detected', 'alert_sent', 'resolved'])
  })

  it('compact mode hides messages', () => {
    const w = mount(IncidentTimeline, {
      global: { stubs },
      props: { events: [mkEvent('detected', 60, 'Down at 02:00')], compact: true },
    })
    expect(w.text()).not.toContain('Down at 02:00')
  })

  it('unknown step falls back to neutral icon + slate color (no crash)', () => {
    const w = mount(IncidentTimeline, {
      global: { stubs },
      props: { events: [mkEvent('comment', 60, 'Note added')] },
    })
    expect(w.find('[data-step="comment"]').exists()).toBe(true)
  })

  it('empty events shows "No events yet"', () => {
    const w = mount(IncidentTimeline, { global: { stubs }, props: { events: [] } })
    expect(w.text()).toContain('No events yet')
  })

  it.each([
    ['escalation_step', 'Escalation step'],
    ['escalation_held', 'Escalation on hold'],
    ['escalation_ended', 'Escalation ended'],
    ['acknowledged', 'Acknowledged'],
    ['reminder', 'Reminder'],
    ['flapping', 'Monitor is flapping'],
    ['flapping_stabilized', 'Monitor stopped flapping'],
  ])('labels the %s entry', (step, label) => {
    const w = mount(IncidentTimeline, { global: { stubs }, props: { events: [mkEvent(step, 60)] } })
    expect(w.text()).toContain(label)
    expect(w.text()).not.toContain(step.includes('_') ? step : `${step}_`)
  })

  it.each([
    [{ by: { name: 'Ada' }, via: 'session' }, 'Acknowledged by Ada'],
    [{ via: 'api_key' }, 'Acknowledged with an API key'],
  ])('takes who acknowledged from the acknowledgement field', (acknowledgement, text) => {
    const w = mount(IncidentTimeline, {
      global: { stubs },
      props: { events: [mkEvent('acknowledged', 60)], acknowledgement },
    })
    expect(w.text()).toContain(text)
  })
})
