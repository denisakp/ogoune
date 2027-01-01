import { describe, expect, it, vi, beforeAll, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises, enableAutoUnmount } from '@vue/test-utils'

const componentsMock = vi.fn()
const tagsMock = vi.fn()
vi.mock('@/services/componentService', () => ({ fetchComponents: () => componentsMock() }))
vi.mock('@/services/tagService', () => ({ fetchTags: () => tagsMock() }))

import PolicyModal from './PolicyModal.vue'
import type { EscalationPolicyInput } from '@/schemas/escalation-policy.schema'

const channels = [
  { id: 'ch-1', name: 'Team Slack' },
  { id: 'ch-2', name: 'Old webhook', disabled_at: '2027-01-01T00:00:00Z' },
]

const policy = (over: Partial<EscalationPolicyInput> = {}): EscalationPolicyInput => ({
  name: 'Payments',
  scope: { kind: 'component', value: 'comp-1' },
  is_active: true,
  steps: [{ delay_minutes: 5, channel_ids: ['ch-1'] }],
  ...over,
})

async function mountModal(initial?: EscalationPolicyInput) {
  const wrapper = mount(PolicyModal, {
    attachTo: document.body,
    props: { open: true, initial, channels },
    global: {
      stubs: { Modal: { template: '<div><slot name="body" /><slot name="footer" /></div>' } },
    },
  })
  await flushPromises()
  return wrapper
}

type Wrapper = Awaited<ReturnType<typeof mountModal>>

const picker = (w: Wrapper, id: string) => w.find(`[data-testid="${id}"]`)

async function pick(w: Wrapper, id: string, label: string) {
  await picker(w, id).trigger('click')
  await flushPromises()
  const option = [...document.querySelectorAll<HTMLElement>('[role="option"]')].find(
    (el) => el.textContent?.trim() === label,
  )
  expect(option, `option "${label}"`).toBeDefined()
  option!.click()
  await flushPromises()
}

async function save(w: Wrapper) {
  await w
    .findAll('button')
    .find((b) => b.text() === 'Save')!
    .trigger('click')
  return w.emitted<[EscalationPolicyInput]>('submit')?.[0]?.[0]
}

describe('PolicyModal', () => {
  enableAutoUnmount(afterEach)

  beforeAll(() => {
    globalThis.ResizeObserver ??= class {
      observe() {}
      unobserve() {}
      disconnect() {}
    }
    Element.prototype.scrollIntoView ??= () => {}
  })

  beforeEach(() => {
    componentsMock.mockReset().mockResolvedValue([{ id: 'comp-1', name: 'Checkout' }])
    tagsMock.mockReset().mockResolvedValue([{ id: 'tag-1', name: 'prod' }])
  })

  it('saves a policy with channel and component identifiers', async () => {
    const w = await mountModal()
    await w.find('input').setValue('Payments')
    await pick(w, 'scope-value', 'Checkout')
    await pick(w, 'step-0-channels', 'Team Slack')

    expect(picker(w, 'step-0-channels').text()).toContain('Team Slack')
    expect(await save(w)).toEqual(policy())
  })

  it('stores the tag identifier and clears the value when the scope kind changes', async () => {
    const w = await mountModal(policy())
    w.findComponent({ name: 'Select' }).vm.$emit('update:modelValue', 'tag')
    await flushPromises()

    expect(await save(w)).toBeUndefined()
    await pick(w, 'scope-value', 'prod')
    expect((await save(w))?.scope).toEqual({ kind: 'tag', value: 'tag-1' })
  })

  it('shows a tag saved by name as that tag', async () => {
    const w = await mountModal(policy({ scope: { kind: 'tag', value: 'prod' } }))

    expect(picker(w, 'scope-value').text()).toBe('prod')
    expect((await save(w))?.scope).toEqual({ kind: 'tag', value: 'tag-1' })
  })

  it('keeps values that no longer exist visible and saved', async () => {
    const gone = policy({
      scope: { kind: 'component', value: 'comp-gone' },
      steps: [{ delay_minutes: 5, channel_ids: ['ch-gone', 'ch-2'] }],
    })
    const w = await mountModal(gone)

    expect(picker(w, 'scope-value').text()).toContain('Deleted component (comp-gone)')
    expect(picker(w, 'step-0-channels').text()).toContain('Deleted channel (ch-gone)')
    expect(picker(w, 'step-0-channels').text()).toContain('Old webhook (disabled)')
    expect(await save(w)).toEqual(gone)
  })

  it('does not call a value deleted when the list cannot be loaded', async () => {
    componentsMock.mockRejectedValue(new Error('down'))
    const w = await mountModal(policy())

    expect(picker(w, 'scope-value').text()).toContain('Unknown component (comp-1)')
    expect(w.text()).toContain('Could not load components and tags')
    expect((await save(w))?.scope).toEqual({ kind: 'component', value: 'comp-1' })
  })

  it('forgets cancelled edits when it opens again', async () => {
    const w = await mountModal(policy())
    await w.find('input').setValue('Changed')
    await w.setProps({ open: false })
    await w.setProps({ open: true })
    expect((w.find('input').element as HTMLInputElement).value).toBe('Payments')
  })

  it('names the pickers', async () => {
    const w = await mountModal()

    expect(picker(w, 'scope-value').attributes('aria-label')).toBe('Component')
    expect(picker(w, 'step-0-channels').attributes('aria-label')).toBe('Channels for step 1')
  })
})
