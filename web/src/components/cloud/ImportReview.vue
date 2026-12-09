<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import type { TableColumn } from '@nuxt/ui'
import { discover, importItems } from '@/services/cloud'
import { fetchChannels } from '@/services/notificationChannelService'
import { importOptionsSchema } from '@/schemas/cloud.schema'
import { cloudErrorMessage } from './cloudMessages'
import type { CloudDiscovery, DiscoveryItem, ImportItemResult } from '@/types/cloud'

const PAGE_SIZE = 50
const props = defineProps<{ connectionId: string }>()
const emit = defineEmits<{ (e: 'done'): void }>()

const loading = ref(true)
const loadError = ref('')
const discovery = ref<CloudDiscovery | null>(null)
const search = ref('')
const page = ref(1)
const selected = ref<Set<string>>(new Set())
const types = ref<Record<string, string>>({})
const interval = ref(60)
const timeout = ref(10)
const channelIds = ref<string[]>([])
const channels = ref<{ id: string; name: string }[]>([])
const optionErrors = ref<Record<string, string>>({})
const importing = ref(false)
const importError = ref('')
const results = ref<ImportItemResult[] | null>(null)

const items = computed<DiscoveryItem[]>(() => discovery.value?.items ?? [])
const filtered = computed(() => {
  const q = search.value.trim().toLowerCase()
  return q ? items.value.filter((i) => i.hostname.toLowerCase().includes(q)) : items.value
})
const pageCount = computed(() => Math.max(1, Math.ceil(filtered.value.length / PAGE_SIZE)))
const pageRows = computed(() =>
  filtered.value.slice((page.value - 1) * PAGE_SIZE, page.value * PAGE_SIZE),
)
const selectable = computed(() => filtered.value.filter((i) => i.state === 'new'))
const allSelected = computed(
  () => selectable.value.length > 0 && selectable.value.every((i) => selected.value.has(i.key)),
)

watch(search, () => (page.value = 1))

function typeOf(i: DiscoveryItem) {
  return types.value[i.key] ?? i.proposed_types[0] ?? ''
}
function toggle(i: DiscoveryItem, on: boolean) {
  if (i.state !== 'new') return
  const s = new Set(selected.value)
  if (on) s.add(i.key)
  else s.delete(i.key)
  selected.value = s
}
/** Acts on the filtered list (all pages), never on hidden rows. */
function toggleAll(on: boolean) {
  const s = new Set(selected.value)
  for (const i of selectable.value) {
    if (on) s.add(i.key)
    else s.delete(i.key)
  }
  selected.value = s
}

async function onImport() {
  optionErrors.value = {}
  importError.value = ''
  const p = importOptionsSchema.safeParse({ interval: interval.value, timeout: timeout.value })
  if (!p.success) {
    for (const e of p.error.issues) optionErrors.value[String(e.path[0])] ??= e.message
    return
  }
  const chosen = items.value.filter((i) => selected.value.has(i.key) && i.state === 'new')
  if (chosen.length === 0) return
  importing.value = true
  try {
    const res = await importItems(props.connectionId, {
      items: chosen.map((i) => ({ key: i.key, type: typeOf(i) })),
      interval: p.data.interval,
      timeout: p.data.timeout,
      notification_channel_ids: channelIds.value,
    })
    results.value = res.results
  } catch (e) {
    importError.value = cloudErrorMessage(e)
  } finally {
    importing.value = false
  }
}

const hostnameOf = (key: string) => items.value.find((i) => i.key === key)?.hostname ?? key
const OUTCOME_LABEL: Record<string, string> = {
  created: 'Created',
  already_imported: 'Already imported',
  not_found: 'Not found',
  failed: 'Failed',
}
const STATE_LABEL: Record<string, string> = {
  new: 'New',
  imported: 'Imported',
  no_longer_found: 'No longer found',
}

onMounted(async () => {
  try {
    const [d, ch] = await Promise.all([
      discover(props.connectionId),
      fetchChannels().catch(() => []),
    ])
    discovery.value = d
    channels.value = ch.map((c) => ({ id: c.id, name: c.name }))
  } catch (e) {
    loadError.value = cloudErrorMessage(e)
  } finally {
    loading.value = false
  }
})

const columns: TableColumn<DiscoveryItem>[] = [
  { id: 'select', header: '' },
  { id: 'hostname', header: 'Hostname' },
  { id: 'state', header: 'State' },
  { id: 'type', header: 'Type' },
]

defineExpose({
  selected,
  search,
  page,
  pageRows,
  filtered,
  toggle,
  toggleAll,
  onImport,
  channelIds,
})
</script>

<template>
  <div class="space-y-4">
    <USkeleton v-if="loading" class="h-48 w-full" />
    <UAlert v-else-if="loadError" color="error" variant="subtle" :description="loadError" />

    <div v-else-if="results" class="space-y-3" data-testid="import-results">
      <ul class="divide-y divide-default rounded-lg border border-default">
        <li
          v-for="r in results"
          :key="r.key"
          class="flex gap-2 p-2 text-sm"
          data-testid="import-result"
        >
          <span class="font-medium">{{ hostnameOf(r.key) }}</span>
          <span class="text-muted">{{ OUTCOME_LABEL[r.outcome] ?? r.outcome }}</span>
          <span v-if="r.message" class="text-muted">{{ r.message }}</span>
        </li>
      </ul>
      <div class="flex justify-end">
        <UButton color="primary" @click="emit('done')">Done</UButton>
      </div>
    </div>

    <template v-else>
      <UAlert
        v-if="discovery?.truncated"
        color="warning"
        variant="subtle"
        description="Results were cut off; refine at the provider or import in several rounds"
        data-testid="truncated-notice"
      />
      <div class="flex items-center gap-3">
        <UInput
          v-model="search"
          placeholder="Search hostname"
          class="w-64"
          data-testid="import-search"
        />
        <UCheckbox
          :model-value="allSelected"
          label="Select all"
          data-testid="select-all"
          @update:model-value="toggleAll(!!$event)"
        />
        <span class="text-xs text-muted">{{ selected.size }} selected</span>
      </div>

      <UTable :data="pageRows" :columns="columns">
        <template #select-cell="{ row }">
          <UCheckbox
            :model-value="selected.has(row.original.key)"
            :disabled="row.original.state !== 'new'"
            data-testid="row-check"
            @update:model-value="toggle(row.original, !!$event)"
          />
        </template>
        <template #hostname-cell="{ row }">{{ row.original.hostname }}</template>
        <template #state-cell="{ row }">
          <UBadge
            :color="row.original.state === 'new' ? 'primary' : 'neutral'"
            variant="subtle"
            size="sm"
          >
            {{ STATE_LABEL[row.original.state] ?? row.original.state }}
          </UBadge>
        </template>
        <template #type-cell="{ row }">
          <USelect
            :model-value="typeOf(row.original)"
            :items="row.original.proposed_types"
            :disabled="row.original.state !== 'new'"
            size="xs"
            data-testid="row-type"
            @update:model-value="types[row.original.key] = String($event)"
          />
        </template>
      </UTable>
      <div
        v-if="pageCount > 1"
        class="flex items-center justify-between text-sm"
        data-testid="pager"
      >
        <span class="text-muted">Page {{ page }} of {{ pageCount }}</span>
        <div class="flex gap-1">
          <UButton
            size="xs"
            variant="soft"
            :disabled="page <= 1"
            data-testid="page-prev"
            @click="page--"
          >
            Previous
          </UButton>
          <UButton
            size="xs"
            variant="soft"
            :disabled="page >= pageCount"
            data-testid="page-next"
            @click="page++"
          >
            Next
          </UButton>
        </div>
      </div>

      <div class="grid grid-cols-2 gap-3">
        <UFormField label="Interval (seconds)" :error="optionErrors.interval">
          <UInput
            v-model.number="interval"
            type="number"
            class="w-full"
            data-testid="import-interval"
          />
        </UFormField>
        <UFormField label="Timeout (seconds)" :error="optionErrors.timeout">
          <UInput
            v-model.number="timeout"
            type="number"
            class="w-full"
            data-testid="import-timeout"
          />
        </UFormField>
      </div>
      <UFormField label="Notification channels">
        <USelectMenu
          v-model="channelIds"
          multiple
          value-key="id"
          label-key="name"
          :items="channels"
          class="w-full"
          data-testid="import-channels"
        />
      </UFormField>
      <UAlert
        v-if="channelIds.length === 0"
        color="warning"
        variant="subtle"
        description="These monitors will not alert anyone"
        data-testid="no-channel-warning"
      />
      <UAlert v-if="importError" color="error" variant="subtle" :description="importError" />
      <div class="flex justify-end">
        <UButton
          color="primary"
          :disabled="selected.size === 0"
          :loading="importing"
          data-testid="import-submit"
          @click="onImport"
        >
          Import {{ selected.size }} monitor{{ selected.size === 1 ? '' : 's' }}
        </UButton>
      </div>
    </template>
  </div>
</template>
