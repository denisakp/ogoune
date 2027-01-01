<script setup lang="ts">
import { computed } from 'vue'
import type { IncidentEventStep } from '@/types'

interface Props {
  events: IncidentEventStep[]
}
const props = defineProps<Props>()

// The result of a send is only recorded in the message of the entry.
const FAILED = /^((Down|Up|Reminder) notification|Escalation step \d+\/\d+( \(.*\))?) failed\b/
const SENT = /^((Down|Up|Reminder) notification|Escalation step \d+\/\d+( \(.*\))?) sent via /

// Entries that are not a real send (skipped channel, reminder anchor) are left out.
function outcomeOf(e: IncidentEventStep): 'sent' | 'failed' | null {
  const message = e.message ?? ''
  if (FAILED.test(message)) return 'failed'
  if (e.step === 'alert_sent' || SENT.test(message)) return 'sent'
  return null
}

const LISTED = ['alert_sent', 'resource_down_alert', 'resource_up_alert', 'reminder', 'escalation_step']

const notifications = computed(() =>
  props.events
    .filter((e) => LISTED.includes(e.step))
    .flatMap((e) => {
      const outcome = outcomeOf(e)
      return outcome ? [{ ...e, outcome }] : []
    })
    .sort((a, b) => new Date(a.created_at).getTime() - new Date(b.created_at).getTime()),
)

function timeOfDay(iso: string): string {
  return new Date(iso).toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit' })
}
</script>

<template>
  <div class="bg-default rounded-lg border border-default overflow-hidden">
    <div class="px-5 py-3 border-b border-default flex items-center justify-between">
      <h3 class="text-sm font-semibold text-highlighted">Notifications</h3>
      <span class="text-xs text-muted">{{ notifications.length }}</span>
    </div>
    <div v-if="notifications.length === 0" class="px-5 py-6 text-sm text-muted text-center">
      No notifications were dispatched for this incident.
    </div>
    <div v-else>
      <div
        v-for="e in notifications"
        :key="e.id"
        class="flex items-center gap-3 px-5 py-2.5 border-b border-muted last:border-0 text-sm"
        data-testid="notification"
      >
        <UIcon name="i-lucide-send" class="size-3.5 text-muted shrink-0" />
        <span class="text-default flex-1 min-w-0 break-words">
          {{ e.message || 'Alert dispatched' }}
        </span>
        <span class="text-xs text-muted font-mono">{{ timeOfDay(e.created_at) }}</span>
        <UBadge
          :color="e.outcome === 'failed' ? 'error' : 'success'"
          :icon="e.outcome === 'failed' ? 'i-lucide-x-circle' : 'i-lucide-check-circle'"
          variant="subtle"
          size="sm"
        >
          {{ e.outcome === 'failed' ? 'Failed' : 'Sent' }}
        </UBadge>
      </div>
    </div>
  </div>
</template>
