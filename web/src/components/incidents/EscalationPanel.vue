<script setup lang="ts">
import { computed } from 'vue'
import type { IncidentEscalation, IncidentEscalationDelivery } from '@/types'

interface Props {
  escalation: IncidentEscalation
}
const props = defineProps<Props>()

const STATUSES = {
  pending: { label: 'Pending', color: 'neutral', icon: 'i-lucide-clock' },
  sending: { label: 'Sending', color: 'info', icon: 'i-lucide-loader' },
  sent: { label: 'Sent', color: 'success', icon: 'i-lucide-check-circle' },
  failed: { label: 'Failed', color: 'error', icon: 'i-lucide-x-circle' },
  skipped: { label: 'Skipped', color: 'warning', icon: 'i-lucide-skip-forward' },
} as const

function statusOf(d: IncidentEscalationDelivery) {
  return (
    STATUSES[d.status as keyof typeof STATUSES] ?? {
      label: d.status,
      color: 'neutral' as const,
      icon: 'i-lucide-circle',
    }
  )
}

const DETAILS: Record<string, string> = {
  disabled: 'The channel is disabled.',
  deleted: 'The channel was deleted.',
  resolved: 'The incident was already resolved.',
  acknowledged: 'The incident was already acknowledged.',
  monitor_paused: 'The monitor was paused or deleted.',
  interrupted: 'Sending was interrupted. The message may not have arrived.',
  not_alerted: 'This channel was never alerted.',
}

const END_REASONS: Record<string, string> = {
  resolved: 'the incident was resolved',
  acknowledged: 'the incident was acknowledged',
  completed: 'every step is done',
  monitor_paused: 'the monitor was paused or deleted',
}

const HOLD_REASONS: Record<string, string> = {
  maintenance: 'a maintenance window is in progress',
  flapping: 'the monitor is flapping',
}

const deliveries = computed(() => props.escalation.deliveries ?? [])
const recoveries = computed(() => deliveries.value.filter((d) => d.step === 0))

const groups = computed(() => {
  const total = props.escalation.total_steps ?? 0
  const steps = Array.from({ length: total }, (_, i) => ({
    key: `step-${i + 1}`,
    title: `Step ${i + 1} of ${total}`,
    rows: deliveries.value.filter((d) => d.step === i + 1),
  }))
  if (recoveries.value.length) {
    steps.push({ key: 'recovery', title: 'Recovery', rows: recoveries.value })
  }
  return steps
})

const summary = computed(() => {
  const e = props.escalation
  if (e.state === 'ended') {
    const reason = e.end_reason ?? ''
    return {
      icon: 'i-lucide-flag',
      text: `Escalation ended: ${END_REASONS[reason] ?? reason}.`,
    }
  }
  if (e.state === 'held') {
    const reason = e.hold_reason ?? ''
    return {
      icon: 'i-lucide-pause-circle',
      text: `Step ${e.next_step} is waiting: ${HOLD_REASONS[reason] ?? reason}.`,
    }
  }
  const due = e.next_due_at ? ` is due on ${new Date(e.next_due_at).toLocaleString()}` : ' is next'
  return { icon: 'i-lucide-clock', text: `Step ${e.next_step}${due}.` }
})
</script>

<template>
  <div class="bg-default rounded-lg border border-default p-5">
    <h3 class="text-base font-semibold text-highlighted">Escalation</h3>
    <p class="text-sm text-muted mb-3">Policy: {{ escalation.policy_name }}</p>
    <p class="flex items-center gap-2 text-sm text-default mb-4" data-testid="escalation-summary">
      <UIcon :name="summary.icon" class="size-4 shrink-0" />
      {{ summary.text }}
    </p>

    <div
      v-for="group in groups"
      :key="group.key"
      class="border-t border-default py-3"
      :data-testid="group.key"
    >
      <h4 class="text-sm font-medium text-highlighted mb-1">{{ group.title }}</h4>
      <p v-if="group.rows.length === 0" class="text-xs text-muted">Nothing sent.</p>
      <ul v-else class="flex flex-col gap-2">
        <li v-for="d in group.rows" :key="d.channel_id" class="text-sm">
          <div class="flex items-center justify-between gap-3">
            <span class="text-default min-w-0 truncate">
              {{ d.channel_name || d.channel_id }}
              <span v-if="d.channel_type" class="text-xs text-muted">({{ d.channel_type }})</span>
            </span>
            <UBadge :color="statusOf(d).color" :icon="statusOf(d).icon" variant="subtle" size="sm">
              {{ statusOf(d).label }}
            </UBadge>
          </div>
          <p v-if="d.detail" class="text-xs text-muted break-words">
            {{ DETAILS[d.detail] ?? d.detail }}
          </p>
        </li>
      </ul>
    </div>
  </div>
</template>
