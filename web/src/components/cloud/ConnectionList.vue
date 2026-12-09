<script setup lang="ts">
import { timeAgo } from '@/libs/date-time.helper'
import { READ_ONLY_UNCONFIRMED_TIP, REASON_MESSAGES } from './cloudMessages'
import type { CloudConnection, CloudProvider, CloudStatusReason } from '@/types/cloud'

const props = defineProps<{
  connections: CloudConnection[]
  providers?: CloudProvider[]
  /** Latest test message per connection id. */
  testMessages?: Record<string, string>
}>()
const emit = defineEmits<{
  (e: 'discover' | 'test' | 'rotate' | 'rename' | 'remove', c: CloudConnection): void
}>()

const providerLabel = (id: string) => props.providers?.find((p) => p.id === id)?.label ?? id
const reasonText = (c: CloudConnection) =>
  c.status_reason ? (REASON_MESSAGES[c.status_reason as CloudStatusReason] ?? '') : ''
</script>

<template>
  <ul class="divide-y divide-default rounded-xl border border-default bg-default">
    <li
      v-for="c in connections"
      :key="c.id"
      class="flex flex-wrap items-start justify-between gap-3 p-4"
      data-testid="cloud-row"
    >
      <div class="space-y-1">
        <div class="flex flex-wrap items-center gap-2">
          <span class="font-semibold text-default">{{ c.name }}</span>
          <span class="text-xs text-muted">{{ providerLabel(c.provider) }}</span>
          <UBadge
            :color="c.status === 'connected' ? 'success' : 'warning'"
            variant="subtle"
            size="sm"
            data-testid="cloud-status"
          >
            {{ c.status === 'connected' ? 'Connected' : 'Needs attention' }}
          </UBadge>
          <UTooltip v-if="!c.read_only_verified" :text="READ_ONLY_UNCONFIRMED_TIP">
            <UBadge color="neutral" variant="outline" size="sm" data-testid="cloud-readonly">
              Read-only not confirmed
            </UBadge>
          </UTooltip>
        </div>
        <p
          v-if="c.status === 'needs_attention' && reasonText(c)"
          class="text-sm text-warning"
          data-testid="cloud-reason"
        >
          {{ reasonText(c) }}
        </p>
        <p class="text-xs text-muted">
          Last used: {{ c.last_used_at ? timeAgo(c.last_used_at) : 'never' }}
        </p>
        <p v-if="testMessages?.[c.id]" class="text-xs text-default" data-testid="cloud-test-result">
          {{ testMessages[c.id] }}
        </p>
      </div>
      <div class="flex flex-wrap gap-1">
        <UButton size="xs" color="primary" data-testid="act-discover" @click="emit('discover', c)">
          Discover
        </UButton>
        <UButton size="xs" variant="soft" data-testid="act-test" @click="emit('test', c)">
          Test
        </UButton>
        <UButton size="xs" variant="soft" data-testid="act-rotate" @click="emit('rotate', c)">
          Rotate
        </UButton>
        <UButton size="xs" variant="soft" data-testid="act-rename" @click="emit('rename', c)">
          Rename
        </UButton>
        <UButton
          size="xs"
          color="error"
          variant="soft"
          data-testid="act-remove"
          @click="emit('remove', c)"
        >
          Remove
        </UButton>
      </div>
    </li>
  </ul>
</template>
