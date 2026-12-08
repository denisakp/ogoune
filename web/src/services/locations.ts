import { getAuthenticatedClient, request } from '@/core/http/client'
import type { components } from '@ogoune/api-types'

type S = components['schemas']
const P = 'github_com_denisakp_ogoune_internal_dto_v1.'

export type Location = S[`${typeof P}LocationResponse`]
export type CreateLocationResult = S[`${typeof P}CreateLocationResponse`]
export type MonitorLocations = S[`${typeof P}MonitorLocationsResponse`]
export type MonitorLocation = S[`${typeof P}MonitorLocationResponse`]
export type LocationResult = S[`${typeof P}LocationResultResponse`]
export type MonitorLocationInput = S[`${typeof P}MonitorLocationInput`]
export type UpdateLocationInput = S[`${typeof P}UpdateLocationRequest`]

/** Id of the instance itself in a monitor's location list. */
export const MAIN_LOCATION_ID = 'main'

const successMsg = (m: string) => ({ headers: { 'x-success-message': m } })
const client = () => getAuthenticatedClient()

export async function listLocations(): Promise<Location[]> {
  const res = await request<{ data: Location[] }>(client(), 'v1/locations')
  return res?.data ?? []
}

export async function createLocation(input: { name: string }): Promise<CreateLocationResult> {
  const res = await request<{ data: CreateLocationResult }>(client(), 'v1/locations', {
    method: 'POST',
    json: input,
  })
  return res.data
}

export async function updateLocation(id: string, input: UpdateLocationInput): Promise<Location> {
  const res = await request<{ data: Location }>(client(), `v1/locations/${id}`, {
    method: 'PATCH',
    json: input,
  })
  return res.data
}

/** Returns the ids of the monitors that fell back to the main instance. */
export async function deleteLocation(id: string): Promise<string[]> {
  const res = await request<{ data: { adjusted_monitors?: string[] } }>(
    client(),
    `v1/locations/${id}`,
    { method: 'DELETE', ...successMsg('Location deleted') },
  )
  return res?.data?.adjusted_monitors ?? []
}

export async function rotateLocationCredential(id: string): Promise<CreateLocationResult> {
  const res = await request<{ data: CreateLocationResult }>(
    client(),
    `v1/locations/${id}/rotate-credential`,
    { method: 'POST' },
  )
  return res.data
}

export async function getMonitorLocations(monitorId: string): Promise<MonitorLocations> {
  const res = await request<{ data: MonitorLocations }>(
    client(),
    `v1/monitors/${monitorId}/locations`,
  )
  return res.data
}

export async function setMonitorLocations(
  monitorId: string,
  input: { locations: MonitorLocationInput[]; required?: number },
): Promise<MonitorLocations> {
  const res = await request<{ data: MonitorLocations }>(
    client(),
    `v1/monitors/${monitorId}/locations`,
    { method: 'PUT', json: input, ...successMsg('Locations saved') },
  )
  return res.data
}
