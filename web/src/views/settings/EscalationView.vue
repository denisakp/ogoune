<script setup lang="ts">
/**
 * Escalation view — policies grid + reorder + stats.
 * Spec 059 US5 / FR-023..FR-026a / FR-039.
 */
import { computed, onMounted, ref } from 'vue'
import escalationService, {
  type EscalationOverview,
  type EscalationPolicy,
} from '@/services/escalationService'
import { fetchChannels } from '@/services/notificationChannelService'
import type { NotificationChannel } from '@/types'
import { useConfirm } from '@/composables/useConfirm'
import type { EscalationPolicyInput } from '@/schemas/escalation-policy.schema'
import PolicyCard from '@/components/settings/escalation/PolicyCard.vue'
import PolicyModal from '@/components/settings/escalation/PolicyModal.vue'

const policies = ref<EscalationPolicy[]>([])
const channels = ref<NotificationChannel[]>([])
const loading = ref(true)
const modalOpen = ref(false)
const editing = ref<EscalationPolicy | null>(null)

// Null when it could not be read: the policies stay usable without it.
const overview = ref<EscalationOverview | null>(null)
const overviewFailed = ref(false)

function duration(seconds: number): string {
  if (seconds < 60) return `${seconds} s`
  const min = Math.round(seconds / 60)
  if (min < 60) return `${min} min`
  const h = Math.floor(min / 60)
  return h < 24 ? `${h} h ${min % 60} min` : `${Math.floor(h / 24)} d ${h % 24} h`
}

const stats = computed(() => {
  const s = overview.value?.stats
  const unread = overviewFailed.value ? 'Could not be read' : ''
  const ack = s?.avg_ack_seconds
  return [
    { label: 'Policies', value: String(policies.value.length), tip: '' },
    { label: 'Monitors covered', value: s ? String(s.covered_monitors ?? 0) : '—', tip: unread },
    { label: 'Escalated (30d)', value: s ? String(s.escalated_30d ?? 0) : '—', tip: unread },
    {
      label: 'Avg time to ack (30d)',
      value: ack == null ? '—' : duration(ack),
      tip: s && ack == null ? 'Nothing acknowledged yet' : unread,
    },
  ]
})

const overviewByPolicy = computed(
  () => new Map((overview.value?.policies ?? []).map((p) => [p.policy_id, p])),
)

let overviewRequest = 0
async function loadOverview() {
  const current = ++overviewRequest
  try {
    const o = await escalationService.overview()
    if (current !== overviewRequest) return
    overview.value = o
    overviewFailed.value = false
  } catch {
    if (current !== overviewRequest) return
    overview.value = null
    overviewFailed.value = true
  }
}

let reorderTimer: ReturnType<typeof setTimeout> | null = null
const pendingReorder = ref(false)

function scheduleReorder() {
  if (reorderTimer) clearTimeout(reorderTimer)
  pendingReorder.value = true
  reorderTimer = setTimeout(async () => {
    try {
      const ids = policies.value.filter((p) => p.is_active).map((p) => p.id)
      const updated = await escalationService.reorder(ids)
      policies.value = updated
      void loadOverview()
    } finally {
      pendingReorder.value = false
    }
  }, 500)
}

async function reload() {
  loading.value = true
  void loadOverview()
  try {
    const [pol, ch] = await Promise.all([escalationService.list(), fetchChannels()])
    policies.value = pol
    channels.value = ch
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editing.value = null
  modalOpen.value = true
}

function openEdit(p: EscalationPolicy) {
  editing.value = p
  modalOpen.value = true
}

async function onSubmit(payload: EscalationPolicyInput) {
  if (editing.value) {
    await escalationService.update(editing.value.id, payload)
  } else {
    await escalationService.create(payload)
  }
  modalOpen.value = false
  await reload()
}

async function onDelete(p: EscalationPolicy) {
  const ok = await useConfirm({
    kind: 'destructive',
    title: `Delete policy "${p.name}"?`,
    body: 'Active incident escalations under this policy will continue, but no new escalations will fire.',
    ctaLabel: 'Delete policy',
  })
  if (!ok) return
  await escalationService.delete(p.id)
  policies.value = policies.value.filter((x) => x.id !== p.id)
  void loadOverview()
}

async function onToggle(p: EscalationPolicy) {
  if (p.is_active) {
    const ok = await useConfirm({
      kind: 'default',
      title: `Disable "${p.name}"?`,
      body: 'Active incident escalations will continue under this policy. New incidents will not trigger this policy until re-enabled.',
      ctaLabel: 'Disable',
    })
    if (!ok) return
  }
  const next = await escalationService.update(p.id, {
    name: p.name,
    scope: p.scope,
    is_active: !p.is_active,
    steps: p.steps,
  })
  policies.value = policies.value.map((x) => (x.id === p.id ? next : x))
  void loadOverview()
}

function moveUp(p: EscalationPolicy) {
  const i = policies.value.findIndex((x) => x.id === p.id)
  if (i <= 0) return
  const arr = [...policies.value]
  ;[arr[i - 1], arr[i]] = [arr[i]!, arr[i - 1]!]
  policies.value = arr
  scheduleReorder()
}

function moveDown(p: EscalationPolicy) {
  const i = policies.value.findIndex((x) => x.id === p.id)
  if (i < 0 || i >= policies.value.length - 1) return
  const arr = [...policies.value]
  ;[arr[i + 1], arr[i]] = [arr[i]!, arr[i + 1]!]
  policies.value = arr
  scheduleReorder()
}

const initialForModal = computed(() => {
  if (!editing.value) return undefined
  return {
    id: editing.value.id,
    name: editing.value.name,
    scope: editing.value.scope,
    is_active: editing.value.is_active,
    steps: editing.value.steps.map((s) => ({
      delay_minutes: s.delay_minutes,
      channel_ids: s.channel_ids,
    })),
  }
})

onMounted(reload)

defineExpose({
  policies,
  stats,
  pendingReorder,
  openCreate,
  onSubmit,
  onDelete,
  onToggle,
  moveUp,
  moveDown,
})
</script>

<template>
  <div class="space-y-6">
    <header class="flex items-start justify-between gap-4">
      <div>
        <h1 class="text-lg font-semibold text-default">Escalation policies</h1>
        <p class="text-sm text-muted">
          When an incident stays open, alert more channels step by step. The first policy in the
          list that matches a monitor applies, alone.
        </p>
      </div>
      <UButton color="primary" icon="i-lucide-plus" @click="openCreate">New policy</UButton>
    </header>

    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-3">
      <div
        v-for="s in stats"
        :key="s.label"
        class="rounded-xl border border-default/40 bg-default p-4 space-y-1"
      >
        <p class="text-xs text-muted uppercase tracking-wide">{{ s.label }}</p>
        <p class="text-xl font-semibold text-default">{{ s.value }}</p>
        <p v-if="s.tip" class="text-[10px] text-muted italic">{{ s.tip }}</p>
      </div>
    </div>

    <USkeleton v-if="loading" class="h-32 w-full" />

    <UEmpty
      v-else-if="policies.length === 0"
      icon="i-lucide-siren"
      title="No escalation policies yet"
      description="Create one to fan out alerts across teams and time."
    >
      <template #actions>
        <UButton color="primary" @click="openCreate">Create your first policy</UButton>
      </template>
    </UEmpty>

    <div v-else class="space-y-3">
      <div v-if="pendingReorder" class="text-xs text-muted flex items-center gap-1.5">
        <UIcon name="i-lucide-loader-2" class="size-3 animate-spin" />
        Saving new order…
      </div>
      <PolicyCard
        v-for="(p, i) in policies"
        :key="p.id"
        :policy="p"
        :overview="overviewByPolicy.get(p.id)"
        :channels="channels"
        :can-move-up="i > 0"
        :can-move-down="i < policies.length - 1"
        @toggle="onToggle"
        @edit="openEdit"
        @delete="onDelete"
        @move-up="moveUp"
        @move-down="moveDown"
      />
    </div>

    <PolicyModal
      v-model:open="modalOpen"
      :initial="initialForModal as unknown as never"
      :channels="channels"
      @submit="onSubmit"
    />
  </div>
</template>
