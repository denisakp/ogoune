import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import LocationCredentialReveal from './LocationCredentialReveal.vue'

const stubs = {
  UAlert: true,
  UButton: { template: '<button @click="$emit(\'click\')"><slot /></button>' },
}

describe('LocationCredentialReveal', () => {
  it('renders the credential and the run command', () => {
    const w = mount(LocationCredentialReveal, {
      props: { credential: 'tok123', instanceUrl: 'https://ogoune.example' },
      global: { stubs },
    })
    expect(w.get('[data-testid="location-credential"]').text()).toBe('tok123')
    expect(w.get('[data-testid="location-command"]').text()).toBe(
      'OGOUNE_URL=https://ogoune.example OGOUNE_LOCATION_TOKEN=tok123 ogoune-agent probe',
    )
  })

  it('copies the credential', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined)
    Object.assign(navigator, { clipboard: { writeText } })
    const w = mount(LocationCredentialReveal, {
      props: { credential: 'tok123', instanceUrl: 'u' },
      global: { stubs },
    })
    await w.get('[data-testid="copy-credential"]').trigger('click')
    expect(writeText).toHaveBeenCalledWith('tok123')
  })
})
