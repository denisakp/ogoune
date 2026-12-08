import { describe, expect, it } from 'vitest'
import { http, HttpResponse } from 'msw'
import {
  createLocation,
  deleteLocation,
  getMonitorLocations,
  listLocations,
  rotateLocationCredential,
  setMonitorLocations,
  updateLocation,
} from './locations'
import { server } from '@/test/msw/server'

describe('locations service', () => {
  it('listLocations unwraps the envelope', async () => {
    server.use(
      http.get('*/v1/locations', () => HttpResponse.json({ data: [{ id: 'l1', name: 'Paris' }] })),
    )
    expect(await listLocations()).toEqual([{ id: 'l1', name: 'Paris' }])
  })

  it('createLocation returns location and one-time credential', async () => {
    let body: unknown
    server.use(
      http.post('*/v1/locations', async ({ request }) => {
        body = await request.json()
        return HttpResponse.json({ data: { location: { id: 'l1' }, credential: 'secret' } })
      }),
    )
    const r = await createLocation({ name: 'Paris' })
    expect(body).toEqual({ name: 'Paris' })
    expect(r.credential).toBe('secret')
  })

  it('updateLocation PATCHes the partial body', async () => {
    let body: unknown
    server.use(
      http.patch('*/v1/locations/l1', async ({ request }) => {
        body = await request.json()
        return HttpResponse.json({ data: { id: 'l1', is_active: false } })
      }),
    )
    await updateLocation('l1', { is_active: false })
    expect(body).toEqual({ is_active: false })
  })

  it('deleteLocation returns adjusted monitors', async () => {
    server.use(
      http.delete('*/v1/locations/l1', () =>
        HttpResponse.json({ data: { adjusted_monitors: ['m1', 'm2'] } }),
      ),
    )
    expect(await deleteLocation('l1')).toEqual(['m1', 'm2'])
  })

  it('rotateLocationCredential returns a new credential', async () => {
    server.use(
      http.post('*/v1/locations/l1/rotate-credential', () =>
        HttpResponse.json({ data: { location: { id: 'l1' }, credential: 'new' } }),
      ),
    )
    expect((await rotateLocationCredential('l1')).credential).toBe('new')
  })

  it('get/setMonitorLocations round-trip', async () => {
    let body: unknown
    server.use(
      http.get('*/v1/monitors/m1/locations', () =>
        HttpResponse.json({ data: { locations: [], required: 1, checks_impaired: false } }),
      ),
      http.put('*/v1/monitors/m1/locations', async ({ request }) => {
        body = await request.json()
        return HttpResponse.json({ data: { locations: [], required: 2 } })
      }),
    )
    expect((await getMonitorLocations('m1')).required).toBe(1)
    const r = await setMonitorLocations('m1', {
      locations: [{ id: 'main', allow_credentials: false }],
      required: 2,
    })
    expect(body).toEqual({ locations: [{ id: 'main', allow_credentials: false }], required: 2 })
    expect(r.required).toBe(2)
  })
})
