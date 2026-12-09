/* eslint-disable @typescript-eslint/no-explicit-any */
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import ImportReview from './ImportReview.vue'

const svc = vi.hoisted(() => ({ discover: vi.fn(), importItems: vi.fn(), fetchChannels: vi.fn() }))
vi.mock('@/services/cloud', () => ({ discover: svc.discover, importItems: svc.importItems }))
vi.mock('@/services/notificationChannelService', () => ({ fetchChannels: svc.fetchChannels }))

const stubs = {
  Table: {
    name: 'Table',
    props: ['data'],
    template:
      '<div><div v-for="r in data" :key="r.key" data-testid="row"><slot name="select-cell" :row="{original:r}" /><slot name="hostname-cell" :row="{original:r}" /></div></div>',
  },
  Checkbox: {
    name: 'Checkbox',
    props: ['modelValue', 'disabled'],
    emits: ['update:modelValue'],
    template:
      '<input type="checkbox" :checked="modelValue" :disabled="disabled" @change="$emit(\'update:modelValue\', $event.target.checked)" />',
  },
  UInput: { name: 'UInput', props: ['modelValue'], template: '<input :value="modelValue" />' },
  UAlert: {
    name: 'UAlert',
    props: ['description'],
    template: '<p class="alert">{{ description }}</p>',
  },
  UButton: { name: 'UButton', template: '<button @click="$emit(\'click\')"><slot /></button>' },
  UBadge: { name: 'UBadge', template: '<span><slot /></span>' },
  UFormField: { name: 'UFormField', template: '<div><slot /></div>' },
  USelect: true,
  USelectMenu: true,
  USkeleton: true,
}

const items = (n: number) =>
  Array.from({ length: n }, (_, i) => ({
    key: `k${i}`,
    hostname: `host${i}.example.com`,
    proposed_types: ['http', 'tcp'],
    state: i % 10 === 0 ? 'imported' : 'new',
  }))

async function mountWith(d: object) {
  svc.discover.mockResolvedValue(d)
  svc.fetchChannels.mockResolvedValue([{ id: 'ch1', name: 'Slack' }])
  const w = mount(ImportReview, { props: { connectionId: 'c1' }, global: { stubs } })
  await flushPromises()
  return w
}

beforeEach(() => vi.clearAllMocks())

describe('ImportReview', () => {
  it('only lets new rows be selected', async () => {
    const w = await mountWith({ items: items(3), truncated: false })
    const boxes = w.findAll('[data-testid="row"] input')
    expect(boxes[0]!.attributes('disabled')).toBeDefined() // imported
    expect(boxes[1]!.attributes('disabled')).toBeUndefined()
    ;(w.vm as any).toggle(items(3)[0], true)
    expect((w.vm as any).selected.size).toBe(0)
  })

  it('search filters and select-all acts on the filtered list only', async () => {
    const w = await mountWith({ items: items(30), truncated: false })
    const vm = w.vm as any
    vm.search = 'host2'
    await flushPromises()
    // host2, host20..host29 -> 11 rows; host20 is imported (i%10==0)
    expect(vm.filtered).toHaveLength(11)
    vm.toggleAll(true)
    expect(vm.selected.size).toBe(10)
    expect([...vm.selected].every((k: string) => k.startsWith('k2'))).toBe(true)
  })

  it('pages 50 rows at a time', async () => {
    const w = await mountWith({ items: items(120), truncated: false })
    const vm = w.vm as any
    expect(w.findAll('[data-testid="row"]')).toHaveLength(50)
    await w.get('[data-testid="page-next"]').trigger('click')
    await w.get('[data-testid="page-next"]').trigger('click')
    expect(vm.page).toBe(3)
    expect(w.findAll('[data-testid="row"]')).toHaveLength(20)
  })

  it('warns when no channel is picked and when truncated', async () => {
    const w = await mountWith({ items: items(2), truncated: true })
    expect(w.get('[data-testid="no-channel-warning"]').text()).toBe(
      'These monitors will not alert anyone',
    )
    expect(w.get('[data-testid="truncated-notice"]').text()).toContain('Results were cut off')
    ;(w.vm as any).channelIds = ['ch1']
    await flushPromises()
    expect(w.find('[data-testid="no-channel-warning"]').exists()).toBe(false)
  })

  it('imports the selection and renders per-item outcomes', async () => {
    svc.importItems.mockResolvedValue({
      results: [
        { key: 'k1', outcome: 'created', monitor_id: 'm1' },
        { key: 'k2', outcome: 'failed', message: 'quota' },
      ],
    })
    const w = await mountWith({ items: items(3), truncated: false })
    const vm = w.vm as any
    vm.toggleAll(true)
    await vm.onImport()
    await flushPromises()
    expect(svc.importItems).toHaveBeenCalledWith('c1', {
      items: [
        { key: 'k1', type: 'http' },
        { key: 'k2', type: 'http' },
      ],
      interval: 60,
      timeout: 10,
      notification_channel_ids: [],
    })
    const rows = w.findAll('[data-testid="import-result"]').map((r) => r.text())
    expect(rows[0]).toContain('Created')
    expect(rows[1]).toContain('Failed')
    expect(rows[1]).toContain('quota')
  })
})
