/* eslint-disable @typescript-eslint/no-explicit-any */
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import ConnectionForm from './ConnectionForm.vue'
import { ValidationError } from '@/core/errors'

const svc = vi.hoisted(() => ({ create: vi.fn(), rotate: vi.fn(), providers: vi.fn() }))
vi.mock('@/services/cloud', () => svc)

const stubs = {
  UFormField: {
    name: 'UFormField',
    props: ['error'],
    template: '<div><slot /><i class="err">{{ error }}</i></div>',
  },
  UInput: {
    name: 'UInput',
    props: ['modelValue', 'type'],
    template: '<input :type="type" :value="modelValue" />',
  },
  USelect: true,
  UAlert: {
    name: 'UAlert',
    props: ['description'],
    template: '<p class="alert">{{ description }}</p>',
  },
  UButton: { name: 'UButton', template: '<button><slot /></button>' },
}

beforeEach(() => {
  vi.clearAllMocks()
  svc.providers.mockResolvedValue([
    { id: 'cloudflare', label: 'Cloudflare', permissions: 'Zone Read' },
  ])
})

describe('ConnectionForm', () => {
  it('shows validation errors and does not call the API', async () => {
    const w = mount(ConnectionForm, { props: { mode: 'create' }, global: { stubs } })
    await flushPromises()
    await (w.vm as any).onSubmit()
    expect(svc.create).not.toHaveBeenCalled()
    expect((w.vm as any).errors.token).toBe('Required')
  })

  it('clears the token after a successful submit and never renders it', async () => {
    svc.create.mockResolvedValue({ id: '1' })
    const w = mount(ConnectionForm, { props: { mode: 'create' }, global: { stubs } })
    await flushPromises()
    const vm = w.vm as any
    vm.provider = 'cloudflare'
    vm.name = 'prod'
    vm.token = 'sekret-token'
    await vm.onSubmit()
    await flushPromises()
    expect(svc.create).toHaveBeenCalledWith({
      provider: 'cloudflare',
      name: 'prod',
      token: 'sekret-token',
    })
    expect(vm.token).toBe('')
    expect(w.emitted('done')).toBeTruthy()
    expect(w.html()).not.toContain('sekret-token')
  })

  it('rotate mode only asks for the token', async () => {
    svc.rotate.mockResolvedValue({})
    const w = mount(ConnectionForm, {
      props: { mode: 'rotate', connectionId: 'c1' },
      global: { stubs },
    })
    await flushPromises()
    expect(w.find('[data-testid="cloud-name"]').exists()).toBe(false)
    const vm = w.vm as any
    vm.token = 'new'
    await vm.onSubmit()
    await flushPromises()
    expect(svc.rotate).toHaveBeenCalledWith('c1', 'new')
    expect(vm.token).toBe('')
  })

  it('maps server field errors and keeps a per-kind message', async () => {
    const err = new ValidationError('bad', { name: ['taken'] })
    err.code = 'TOKEN_INVALID'
    svc.create.mockRejectedValue(err)
    const w = mount(ConnectionForm, { props: { mode: 'create' }, global: { stubs } })
    await flushPromises()
    const vm = w.vm as any
    Object.assign(vm, { provider: 'cloudflare', name: 'n', token: 't' })
    await vm.onSubmit()
    expect(vm.errors.name).toBe('taken')
    expect(vm.formError).toContain('rejected this token')
  })
})
