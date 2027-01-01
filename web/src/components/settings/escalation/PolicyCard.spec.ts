import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import PolicyCard from './PolicyCard.vue'
import type { EscalationPolicy, EscalationPolicyOverview } from '@/services/escalationService'

const policy: EscalationPolicy = {
  id: 'p',
  name: 'Payments on call',
  scope: { kind: 'component', value: 'comp-1' },
  is_active: true,
  priority: 1,
  steps: [
    { delay_minutes: 5, channel_ids: ['ops'] },
    { delay_minutes: 10, channel_ids: ['off', 'gone'] },
  ],
}
const channels = [
  { id: 'ops', name: 'Ops Slack', disabled_at: null },
  { id: 'off', name: 'Old mail', disabled_at: '2026-01-01T00:00:00Z' },
]

function card(
  overview?: Partial<EscalationPolicyOverview>,
  change: Partial<EscalationPolicy> = {},
) {
  return mount(PolicyCard, {
    props: {
      policy: { ...policy, ...change },
      channels,
      canMoveUp: false,
      canMoveDown: false,
      overview: overview && {
        policy_id: 'p',
        scope_label: 'Payments',
        covered_monitors: 3,
        problems: [],
        ...overview,
      },
    },
    global: { stubs: { UAlert: { props: ['title'], template: '<div>{{ title }}</div>' } } },
  })
}

describe('PolicyCard', () => {
  it('names the scope, the channels and every delay, the first included', () => {
    const w = card({})
    expect(w.text()).toContain('Component · Payments')
    expect(w.find('[data-testid="policy-coverage"]').text()).toContain('3 monitors covered')
    expect(w.findAll('[data-testid="step-delay"]').map((x) => x.text())).toEqual([
      '5 min after opening',
      '+10 min',
    ])
    expect(w.findAll('[data-testid="step-channels"]').map((x) => x.text())).toEqual([
      'Ops Slack',
      'Old mail (disabled), Deleted channel',
    ])
    expect(w.find('[data-testid="policy-problem"]').exists()).toBe(false)
  })

  it('says why a policy or a step reaches nobody', () => {
    const w = card({
      covered_monitors: 0,
      problems: [{ kind: 'no_monitor' }, { kind: 'step_unreachable', step: 2 }],
    })
    const texts = w.findAll('[data-testid="policy-problem"]').map((x) => x.text())
    expect(texts[0]).toContain('No monitor is covered')
    expect(texts[1]).toContain('Step 2 reaches nobody')
    expect(card({ problems: [{ kind: 'scope_missing' }] }).text()).toContain('no longer exists')
  })

  it('claims no coverage for an inactive policy or without the overview', () => {
    expect(card({}, { is_active: false }).find('[data-testid="policy-coverage"]').exists()).toBe(
      false,
    )
    const w = card()
    expect(w.find('[data-testid="policy-coverage"]').exists()).toBe(false)
    expect(w.text()).toContain('Component · comp-1')
  })
})
