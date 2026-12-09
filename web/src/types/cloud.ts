// TODO: swap these hand-written types for @ogoune/api-types after `make gen-fe-types` (spec 100).

export type CloudStatus = 'connected' | 'needs_attention'
export type CloudStatusReason =
  | 'invalid_token'
  | 'insufficient_permission'
  | 'rate_limited'
  | 'unreachable'

export interface CloudProvider {
  id: string
  label: string
  /** Required permissions text shown under the provider field. */
  permissions: string
}

export interface CloudConnection {
  id: string
  provider: string
  name: string
  status: CloudStatus
  status_reason?: CloudStatusReason | '' | null
  read_only_verified: boolean
  last_used_at?: string | null
  created_at: string
}

export interface CloudTestResult {
  ok: boolean
  read_only_verified: boolean
  message: string
}

export type DiscoveryState = 'new' | 'imported' | 'no_longer_found'

export interface DiscoveryItem {
  key: string
  hostname: string
  proposed_types: string[]
  state: DiscoveryState
}

export interface CloudDiscovery {
  items: DiscoveryItem[]
  truncated: boolean
  skipped_wildcards?: number
  fetched_at?: string
}

export interface ImportRequest {
  items: { key: string; type: string }[]
  interval?: number
  timeout?: number
  notification_channel_ids?: string[]
}

export type ImportOutcome = 'created' | 'already_imported' | 'not_found' | 'failed'

export interface ImportItemResult {
  key: string
  outcome: ImportOutcome
  monitor_id?: string
  message?: string
}

export interface CloudImportResult {
  results: ImportItemResult[]
}
