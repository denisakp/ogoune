<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ValidationError } from '@/core/errors'
import {
  MAIN_LOCATION_ID,
  getMonitorLocations,
  listLocations,
  setMonitorLocations,
  type Location,
  type MonitorLocation,
  type MonitorLocations,
} from '@/services/locations'
import { defaultRequired, monitorLocationsSchema } from '@/schemas/location.schema'
import { timeAgo } from '@/libs/date-time.helper'

interface Props {
  monitorId: string
  /** True when the monitor has stored credentials (shows the per-location toggle). */
  hasCredentials?: boolean
}
const props = withDefaults(defineProps<Props>(), { hasCredentials: false })

interface Option {
  id: string
  name: string
}

const loading = ref(true)
const saving = ref(false)
const loadFailed = ref(false)
const status = ref<MonitorLocations | null>(null)
const options = ref<Option[]>([{ id: MAIN_LOCATION_ID, name: 'Main instance' }])
const selected = ref<Record<string, boolean>>({})
const allowCreds = ref<Record<string, boolean>>({})
const required = ref(1)
const requiredAuto = ref(true)
const errors = ref<Record<string, string>>({})

const selectedIds = computed(() =>
  options.value.filter((o) => selected.value[o.id]).map((o) => o.id),
)
const requiredItems = computed(() =>
  Array.from({ length: selectedIds.value.length }, (_, i) => ({
    value: i + 1,
    label: `${i + 1} of ${selectedIds.value.length} must fail`,
  })),
)

const RESULT_BADGE: Record<string, { color: 'success' | 'error' | 'neutral'; label: string }> = {
  up: { color: 'success', label: 'Up' },
  down: { color: 'error', label: 'Down' },
  silent: { color: 'neutral', label: 'Not reporting' },
}

function badgeFor(l: MonitorLocation) {
  const s = l.last_result?.status
  return s
    ? (RESULT_BADGE[s] ?? RESULT_BADGE.silent!)
    : { color: 'neutral' as const, label: 'No result yet' }
}

function syncAuto() {
  if (requiredAuto.value) required.value = defaultRequired(Math.max(selectedIds.value.length, 1))
  else if (required.value > selectedIds.value.length) required.value = selectedIds.value.length
}

function applyStatus(s: MonitorLocations) {
  status.value = s
  const sel: Record<string, boolean> = {}
  const creds: Record<string, boolean> = {}
  for (const l of s.locations ?? []) {
    if (!l.id) continue
    sel[l.id] = true
    creds[l.id] = !!l.allow_credentials
    if (!options.value.some((o) => o.id === l.id)) {
      options.value.push({ id: l.id, name: l.name ?? l.id })
    }
  }
  selected.value = sel
  allowCreds.value = creds
  requiredAuto.value = !s.required_explicit
  required.value = s.required ?? defaultRequired(Object.keys(sel).length || 1)
  syncAuto()
}

async function load() {
  loading.value = true
  loadFailed.value = false
  try {
    const [probes, s] = await Promise.all([
      listLocations().catch(() => [] as Location[]),
      getMonitorLocations(props.monitorId),
    ])
    options.value = [
      { id: MAIN_LOCATION_ID, name: 'Main instance' },
      ...probes
        .filter((p) => p.id && p.is_active !== false)
        .map((p) => ({ id: p.id as string, name: p.name ?? (p.id as string) })),
    ]
    applyStatus(s)
  } catch {
    loadFailed.value = true
  } finally {
    loading.value = false
  }
}

function toggle(id: string, v: boolean) {
  selected.value = { ...selected.value, [id]: v }
  syncAuto()
}

function setRequired(v: number) {
  required.value = v
  requiredAuto.value = false
}

async function save() {
  errors.value = {}
  const payload = {
    locations: selectedIds.value.map((id) => ({
      id,
      allow_credentials: props.hasCredentials ? !!allowCreds.value[id] : false,
    })),
    required: requiredAuto.value ? undefined : required.value,
  }
  const parsed = monitorLocationsSchema.safeParse(payload)
  if (!parsed.success) {
    const errs: Record<string, string> = {}
    for (const issue of parsed.error.issues)
      errs[String(issue.path[0] ?? 'locations')] = issue.message
    errors.value = errs
    return
  }
  saving.value = true
  try {
    applyStatus(await setMonitorLocations(props.monitorId, parsed.data))
  } catch (e) {
    if (e instanceof ValidationError) {
      const errs: Record<string, string> = {}
      for (const [k, v] of Object.entries(e.fieldErrors)) errs[k] = v.join(', ')
      errors.value = errs
    } else {
      throw e
    }
  } finally {
    saving.value = false
  }
}

onMounted(load)

defineExpose({
  selected,
  allowCreds,
  required,
  requiredAuto,
  errors,
  status,
  toggle,
  setRequired,
  save,
  load,
})
</script>

<template>
  <div class="space-y-4" data-testid="monitor-locations-panel">
    <USkeleton v-if="loading" class="h-24 w-full" />
    <p v-else-if="loadFailed" class="text-sm text-muted">
      Locations are unavailable for this monitor.
    </p>

    <template v-else>
      <UAlert
        v-if="status?.not_checked"
        color="error"
        variant="subtle"
        icon="i-lucide-triangle-alert"
        title="Not being checked"
        description="No location answered its latest round. Do not read this monitor as healthy."
        data-testid="alert-not-checked"
      />
      <UAlert
        v-else-if="status?.checks_impaired"
        color="warning"
        variant="subtle"
        icon="i-lucide-triangle-alert"
        title="Checks impaired: a location is not reporting"
        data-testid="alert-impaired"
      />

      <ul class="divide-y divide-default rounded-lg border border-default">
        <li v-for="o in options" :key="o.id" class="flex items-center justify-between gap-3 p-3">
          <UCheckbox
            :model-value="!!selected[o.id]"
            :label="o.name"
            :data-testid="`loc-${o.id}`"
            @update:model-value="toggle(o.id, !!$event)"
          />
          <USwitch
            v-if="hasCredentials && selected[o.id]"
            v-model="allowCreds[o.id]"
            label="Allow stored credentials"
            size="sm"
            :data-testid="`creds-${o.id}`"
          />
        </li>
      </ul>
      <p v-if="errors.locations" class="text-sm text-error">{{ errors.locations }}</p>

      <UFormField label="Alert when" :error="errors.required">
        <USelect
          :model-value="required"
          :items="requiredItems"
          class="w-60"
          data-testid="required-select"
          @update:model-value="setRequired(Number($event))"
        />
      </UFormField>

      <div class="flex justify-end">
        <UButton color="primary" :loading="saving" data-testid="save-locations" @click="save">
          Save locations
        </UButton>
      </div>

      <div v-if="status?.locations?.length" class="space-y-2">
        <h4 class="text-sm font-semibold text-highlighted">Latest result per location</h4>
        <ul class="divide-y divide-default rounded-lg border border-default">
          <li
            v-for="l in status.locations"
            :key="l.id"
            class="flex items-center justify-between gap-3 p-3 text-sm"
            :data-testid="`result-${l.id}`"
          >
            <span class="font-medium text-default">{{ l.name }}</span>
            <span class="flex items-center gap-3 text-muted">
              <span v-if="l.last_result?.response_time_ms != null">
                {{ l.last_result.response_time_ms }} ms
              </span>
              <span v-if="l.last_result?.cause" class="max-w-48 truncate">{{
                l.last_result.cause
              }}</span>
              <span v-if="l.last_result?.received_at">{{
                timeAgo(l.last_result.received_at)
              }}</span>
              <UBadge v-if="l.last_result?.late" color="warning" variant="subtle" size="xs"
                >late</UBadge
              >
              <UBadge :color="badgeFor(l).color" variant="subtle" size="sm">{{
                badgeFor(l).label
              }}</UBadge>
            </span>
          </li>
        </ul>
      </div>
    </template>
  </div>
</template>
