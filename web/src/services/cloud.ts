import { getAuthenticatedClient, request } from '@/core/http/client'
import type {
  CloudConnection,
  CloudDiscovery,
  CloudImportResult,
  CloudProvider,
  CloudTestResult,
  ImportRequest,
} from '@/types/cloud'

const BASE = 'v1/cloud/connections'
const client = () => getAuthenticatedClient()
// Failures are rendered inline with a per-kind message, so skip the generic toast.
const inlineErrors = { 'x-skip-error-toast': '1' }
const successMsg = (m: string) => ({ headers: { ...inlineErrors, 'x-success-message': m } })

export async function providers(): Promise<CloudProvider[]> {
  const res = await request<{ data: CloudProvider[] }>(client(), `${BASE}/providers`)
  return res?.data ?? []
}

export async function list(): Promise<CloudConnection[]> {
  const res = await request<{ data: CloudConnection[] }>(client(), BASE)
  return res?.data ?? []
}

export async function get(id: string): Promise<CloudConnection> {
  const res = await request<{ data: CloudConnection }>(client(), `${BASE}/${id}`)
  return res.data
}

export async function create(input: {
  provider: string
  name: string
  token: string
}): Promise<CloudConnection> {
  const res = await request<{ data: CloudConnection }>(client(), BASE, {
    method: 'POST',
    json: input,
    ...successMsg('Connection created'),
  })
  return res.data
}

export async function rename(id: string, name: string): Promise<CloudConnection> {
  const res = await request<{ data: CloudConnection }>(client(), `${BASE}/${id}`, {
    method: 'PATCH',
    json: { name },
    ...successMsg('Connection renamed'),
  })
  return res.data
}

export async function rotate(id: string, token: string): Promise<CloudConnection> {
  const res = await request<{ data: CloudConnection }>(client(), `${BASE}/${id}/rotate`, {
    method: 'POST',
    json: { token },
    ...successMsg('Token rotated'),
  })
  return res.data
}

export async function test(id: string): Promise<CloudTestResult> {
  const res = await request<{ data: CloudTestResult }>(client(), `${BASE}/${id}/test`, {
    method: 'POST',
    headers: { ...inlineErrors, 'x-skip-success-toast': '1' },
  })
  return res.data
}

export async function remove(id: string): Promise<void> {
  await request<unknown>(client(), `${BASE}/${id}`, {
    method: 'DELETE',
    ...successMsg('Connection removed'),
  })
}

export async function discover(id: string): Promise<CloudDiscovery> {
  const res = await request<{ data: CloudDiscovery }>(client(), `${BASE}/${id}/discoveries`, {
    headers: inlineErrors,
  })
  return res.data
}

export async function importItems(id: string, input: ImportRequest): Promise<CloudImportResult> {
  const res = await request<{ data: CloudImportResult }>(client(), `${BASE}/${id}/import`, {
    method: 'POST',
    json: input,
    headers: { ...inlineErrors, 'x-skip-success-toast': '1' },
  })
  return res.data
}
