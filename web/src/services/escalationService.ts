import type { components } from '@ogoune/api-types'
import { getAuthenticatedClient, request } from '@/core/http/client'

const SKIP_SUCCESS = { headers: { 'x-skip-success-toast': '1' } }

export interface EscalationStep {
  id?: string
  delay_minutes: number
  channel_ids: string[]
}

export type EscalationScope = { kind: 'component'; value: string } | { kind: 'tag'; value: string }

export interface EscalationPolicy {
  id: string
  name: string
  scope: EscalationScope
  is_active: boolean
  priority: number
  steps: EscalationStep[]
}

export type EscalationPolicyInput = Omit<EscalationPolicy, 'id' | 'priority'>

export type EscalationOverview =
  components['schemas']['github_com_denisakp_ogoune_internal_dto_v1.EscalationOverviewResponse']
export type EscalationPolicyOverview =
  components['schemas']['github_com_denisakp_ogoune_internal_dto_v1.EscalationPolicyOverviewResponse']

interface Envelope<T> {
  data: T
}

const escalationService = {
  /** What the policies cover today, and their figures over 30 days. */
  async overview(): Promise<EscalationOverview> {
    const r = await request<Envelope<EscalationOverview>>(
      getAuthenticatedClient(),
      'v1/escalation/overview',
      SKIP_SUCCESS,
    )
    return r.data
  },

  async list(): Promise<EscalationPolicy[]> {
    const r = await request<Envelope<EscalationPolicy[]>>(
      getAuthenticatedClient(),
      'escalation-policies',
      SKIP_SUCCESS,
    )
    return r.data
  },

  async create(payload: EscalationPolicyInput): Promise<EscalationPolicy> {
    const r = await request<Envelope<EscalationPolicy>>(
      getAuthenticatedClient(),
      'escalation-policies',
      { method: 'POST', json: payload },
    )
    return r.data
  },

  async update(id: string, payload: EscalationPolicyInput): Promise<EscalationPolicy> {
    const r = await request<Envelope<EscalationPolicy>>(
      getAuthenticatedClient(),
      `escalation-policies/${id}`,
      { method: 'PATCH', json: payload },
    )
    return r.data
  },

  async delete(id: string): Promise<void> {
    await request<void>(getAuthenticatedClient(), `escalation-policies/${id}`, {
      method: 'DELETE',
    })
  },

  async reorder(order: string[]): Promise<EscalationPolicy[]> {
    const r = await request<Envelope<EscalationPolicy[]>>(
      getAuthenticatedClient(),
      'escalation-policies/reorder',
      { method: 'PATCH', json: { order } },
    )
    return r.data
  },
}

export default escalationService
