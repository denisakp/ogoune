<script setup lang="ts">
import { h, onMounted, ref, resolveComponent } from 'vue'
import type { TableColumn } from '@nuxt/ui'
import {
  createLocation,
  deleteLocation,
  listLocations,
  rotateLocationCredential,
  updateLocation,
  type Location,
} from '@/services/locations'
import { useConfirm } from '@/composables/useConfirm'
import { timeAgo } from '@/libs/date-time.helper'
import LocationNameModal from '@/components/locations/LocationNameModal.vue'
import LocationCredentialReveal from '@/components/locations/LocationCredentialReveal.vue'

const locations = ref<Location[]>([])
const loading = ref(true)
const nameModalOpen = ref(false)
const renaming = ref<Location | null>(null)
const reveal = ref<{ name: string; credential: string } | null>(null)
const revealOpen = ref(false)

const instanceUrl = (() => {
  const base = import.meta.env.VITE_API_BASE_URL as string | undefined
  if (base && /^https?:\/\//.test(base)) return base.replace(/\/api\/?$/, '').replace(/\/$/, '')
  return typeof window !== 'undefined' ? window.location.origin : ''
})()

const STATE_BADGE: Record<string, { color: 'neutral' | 'success' | 'error'; label: string }> = {
  never: { color: 'neutral', label: 'Never connected' },
  online: { color: 'success', label: 'Online' },
  offline: { color: 'error', label: 'Offline' },
}

async function reload() {
  loading.value = true
  try {
    locations.value = await listLocations()
  } catch {
    locations.value = []
  } finally {
    loading.value = false
  }
}

function openCreate() {
  renaming.value = null
  nameModalOpen.value = true
}

function openRename(l: Location) {
  renaming.value = l
  nameModalOpen.value = true
}

async function onNameSubmit(name: string) {
  if (renaming.value?.id) {
    await updateLocation(renaming.value.id, { name })
    nameModalOpen.value = false
    await reload()
    return
  }
  const res = await createLocation({ name })
  nameModalOpen.value = false
  reveal.value = { name: res.location?.name ?? name, credential: res.credential ?? '' }
  revealOpen.value = true
  await reload()
}

async function toggleActive(l: Location) {
  if (!l.id) return
  await updateLocation(l.id, { is_active: !l.is_active })
  await reload()
}

async function onRotate(l: Location) {
  if (!l.id) return
  const ok = await useConfirm({
    kind: 'destructive',
    title: `Rotate credential for "${l.name}"?`,
    body: 'The current credential stops working immediately. Update the probe with the new one.',
    ctaLabel: 'Rotate credential',
  })
  if (!ok) return
  const res = await rotateLocationCredential(l.id)
  reveal.value = { name: l.name ?? '', credential: res.credential ?? '' }
  revealOpen.value = true
  await reload()
}

async function onDelete(l: Location) {
  if (!l.id) return
  const ok = await useConfirm({
    kind: 'destructive',
    title: `Delete location "${l.name}"?`,
    body: 'Monitors that only used this location will fall back to the main instance. Monitors using several locations keep the others.',
    ctaLabel: 'Delete location',
  })
  if (!ok) return
  await deleteLocation(l.id)
  await reload()
}

onMounted(reload)

const columns: TableColumn<Location>[] = [
  {
    id: 'name',
    header: 'Location',
    cell: ({ row }) =>
      h('div', { class: 'space-y-0.5' }, [
        h('span', { class: 'font-semibold text-default' }, row.original.name),
        h(
          'p',
          { class: 'text-xs text-muted font-mono' },
          `${row.original.credential_prefix ?? ''}…`,
        ),
      ]),
  },
  {
    id: 'state',
    header: 'Status',
    cell: ({ row }) => {
      const l = row.original
      const b = STATE_BADGE[l.state ?? 'never'] ?? STATE_BADGE.never!
      return h('div', { class: 'flex items-center gap-2' }, [
        h(
          resolveComponent('UBadge'),
          { color: b.color, variant: 'subtle', size: 'sm' },
          () => b.label,
        ),
        l.is_active === false
          ? h(
              resolveComponent('UBadge'),
              { color: 'neutral', variant: 'outline', size: 'sm' },
              () => 'Disabled',
            )
          : null,
      ])
    },
  },
  {
    id: 'last_seen',
    header: 'Last seen',
    cell: ({ row }) =>
      h(
        'span',
        { class: 'text-default' },
        row.original.last_seen_at ? timeAgo(row.original.last_seen_at) : '—',
      ),
  },
  {
    id: 'capabilities',
    header: 'Capabilities',
    cell: ({ row }) => {
      const caps = row.original.capabilities ?? []
      if (caps.length === 0) return h('span', { class: 'text-muted' }, '—')
      return h(
        'div',
        { class: 'flex flex-wrap gap-1' },
        caps.map((c) =>
          h(
            resolveComponent('UBadge'),
            { color: 'neutral', variant: 'subtle', size: 'xs' },
            () => c,
          ),
        ),
      )
    },
  },
  {
    id: 'actions',
    header: '',
    cell: ({ row }) => {
      const l = row.original
      return h(
        resolveComponent('UDropdownMenu'),
        {
          items: [
            { label: 'Rename', icon: 'i-lucide-pencil', onSelect: () => openRename(l) },
            {
              label: l.is_active ? 'Disable' : 'Enable',
              icon: l.is_active ? 'i-lucide-pause' : 'i-lucide-play',
              onSelect: () => toggleActive(l),
            },
            {
              label: 'Rotate credential',
              icon: 'i-lucide-refresh-cw',
              onSelect: () => onRotate(l),
            },
            {
              label: 'Delete',
              icon: 'i-lucide-trash-2',
              color: 'error',
              onSelect: () => onDelete(l),
            },
          ],
        },
        () =>
          h(resolveComponent('UButton'), {
            variant: 'ghost',
            size: 'xs',
            icon: 'i-lucide-more-horizontal',
          }),
      )
    },
  },
]

defineExpose({
  locations,
  reveal,
  columns,
  onNameSubmit,
  toggleActive,
  onRotate,
  onDelete,
  openCreate,
  openRename,
})
</script>

<template>
  <div class="space-y-6">
    <header class="flex items-start justify-between gap-4">
      <div>
        <h1 class="text-2xl font-bold text-default">Locations</h1>
        <p class="text-sm text-muted">
          Run checks from several places and alert only when enough of them agree
        </p>
      </div>
      <UButton color="primary" icon="i-lucide-plus" data-testid="add-location" @click="openCreate">
        Add location
      </UButton>
    </header>

    <USkeleton v-if="loading" class="h-48 w-full" />

    <UEmpty
      v-else-if="locations.length === 0"
      icon="i-lucide-map-pin"
      title="No probe locations yet"
      description="Monitors are checked from this instance. Add a location to also check from a remote probe."
    >
      <template #actions>
        <UButton color="primary" @click="openCreate">Add your first location</UButton>
      </template>
    </UEmpty>

    <div v-else class="overflow-hidden rounded-xl border border-default bg-default">
      <UTable :data="locations" :columns="columns" />
    </div>

    <LocationNameModal
      v-model:open="nameModalOpen"
      :initial-name="renaming?.name"
      :title="renaming ? 'Rename location' : 'Add location'"
      :submit-label="renaming ? 'Rename' : 'Create'"
      @submit="onNameSubmit"
    />

    <UModal v-model:open="revealOpen" :title="`Credential for ${reveal?.name ?? ''}`">
      <template #body>
        <LocationCredentialReveal
          v-if="reveal"
          :credential="reveal.credential"
          :instance-url="instanceUrl"
        />
      </template>
      <template #footer>
        <div class="flex justify-end w-full">
          <UButton color="primary" @click="revealOpen = false">Done</UButton>
        </div>
      </template>
    </UModal>
  </div>
</template>
