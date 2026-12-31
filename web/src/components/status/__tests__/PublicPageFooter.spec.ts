import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import PublicPageFooter from '../PublicPageFooter.vue'

describe('PublicPageFooter', () => {
  it('always shows the "Powered by Ogoune" credit', () => {
    const w = mount(PublicPageFooter)
    const credit = w.find('[data-testid="powered-by"]')
    expect(credit.text()).toBe('Powered by Ogoune')
    expect(credit.attributes('href')).toBe('https://github.com/denisakp/ogoune')
  })

  it('shows the operator copyright next to the credit when a brand is set', () => {
    const w = mount(PublicPageFooter, { props: { brandName: 'Acme' } })
    expect(w.find('[data-testid="copyright"]').text()).toContain('Acme')
    expect(w.find('[data-testid="powered-by"]').exists()).toBe(true)
  })

  it('renders the back link only when backHref is given', () => {
    expect(mount(PublicPageFooter).find('[data-testid="back-link"]').exists()).toBe(false)
    const w = mount(PublicPageFooter, { props: { backHref: '/' } })
    expect(w.find('[data-testid="back-link"]').text()).toContain('Current Status')
  })
})
