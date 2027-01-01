<script setup lang="ts">
/**
 * Escalation policy card: what it covers, its steps, and what stops it from
 * reaching someone. Specs 059 and 101.
 */
import { computed } from 'vue'
import type { EscalationPolicy, EscalationPolicyOverview } from '@/services/escalationService'
import type { NotificationChannel } from '@/types'

interface Props {
  policy: EscalationPolicy
  /** Absent when the overview could not be read. */
  overview?: EscalationPolicyOverview
  channels: Pick<NotificationChannel, 'id' | 'name' | 'disabled_at'>[]
  canMoveUp: boolean
  canMoveDown: boolean
}
const props = defineProps<Props>()
defineEmits<{
  (e: 'toggle', v: EscalationPolicy): void
  (e: 'edit', v: EscalationPolicy): void
  (e: 'delete', v: EscalationPolicy): void
  (e: 'move-up', v: EscalationPolicy): void
  (e: 'move-down', v: EscalationPolicy): void
}>()

const noun = computed(() => (props.policy.scope.kind === 'component' ? 'component' : 'tag'))

const scopeLabel = computed(() => {
  const kind = noun.value === 'component' ? 'Component' : 'Tag'
  return `${kind} · ${props.overview?.scope_label || props.policy.scope.value}`
})

const coverage = computed(() => {
  if (!props.overview || !props.policy.is_active) return ''
  const n = props.overview.covered_monitors ?? 0
  return `${n} monitor${n === 1 ? '' : 's'} covered`
})

const problems = computed(() =>
  (props.overview?.problems ?? []).map((p) => {
    switch (p.kind) {
      case 'scope_missing':
        return `The ${noun.value} of this policy no longer exists: it covers nothing.`
      case 'no_monitor':
        return `No monitor is covered: the ${noun.value} has no active monitor, or a policy above takes them all.`
      case 'step_unreachable':
        return `Step ${p.step} reaches nobody: its channels are disabled or deleted.`
      default:
        return 'This policy has a problem. Edit it to check its settings.'
    }
  }),
)

const steps = computed(() =>
  props.policy.steps.map((s, i) => ({
    number: i + 1,
    delay: i === 0 ? `${s.delay_minutes} min after opening` : `+${s.delay_minutes} min`,
    channels: s.channel_ids
      .map((id) => {
        const c = props.channels.find((x) => x.id === id)
        if (!c) return 'Deleted channel'
        return c.disabled_at ? `${c.name} (disabled)` : c.name
      })
      .join(', '),
  })),
)
</script>

<template>
  <article
    class="rounded-xl border bg-default px-4 py-3 space-y-3"
    :class="policy.is_active ? 'border-default/40' : 'border-default/20 opacity-70'"
  >
    <header class="flex items-center gap-3">
      <div class="flex flex-col gap-1">
        <UButton
          size="xs"
          variant="ghost"
          icon="i-lucide-chevron-up"
          :aria-label="`Move ${policy.name} up`"
          :disabled="!canMoveUp"
          @click="$emit('move-up', policy)"
        />
        <UButton
          size="xs"
          variant="ghost"
          icon="i-lucide-chevron-down"
          :aria-label="`Move ${policy.name} down`"
          :disabled="!canMoveDown"
          @click="$emit('move-down', policy)"
        />
      </div>

      <div class="flex-1 min-w-0">
        <div class="flex items-center gap-2 flex-wrap">
          <span class="text-sm font-semibold text-default">{{ policy.name }}</span>
          <UBadge color="neutral" variant="subtle" size="xs">Priority {{ policy.priority }}</UBadge>
          <UBadge v-if="!policy.is_active" color="neutral" variant="subtle" size="xs">
            Inactive
          </UBadge>
        </div>
        <p class="text-xs text-muted">
          {{ scopeLabel }}
          <span v-if="coverage" data-testid="policy-coverage">· {{ coverage }}</span>
        </p>
      </div>

      <USwitch
        :model-value="policy.is_active"
        :aria-label="`Toggle ${policy.name}`"
        @update:model-value="$emit('toggle', policy)"
      />

      <UDropdownMenu
        :items="[
          { label: 'Edit', icon: 'i-lucide-pencil', onSelect: () => $emit('edit', policy) },
          { label: 'Delete', icon: 'i-lucide-trash-2', onSelect: () => $emit('delete', policy) },
        ]"
      >
        <UButton
          size="xs"
          variant="ghost"
          icon="i-lucide-more-vertical"
          :aria-label="`Actions for ${policy.name}`"
        />
      </UDropdownMenu>
    </header>

    <UAlert
      v-for="p in problems"
      :key="p"
      data-testid="policy-problem"
      color="warning"
      variant="soft"
      icon="i-lucide-triangle-alert"
      :title="p"
    />

    <ol class="flex items-center gap-1 overflow-x-auto pb-1">
      <li v-for="s in steps" :key="s.number" class="flex items-center gap-1 shrink-0">
        <span
          class="rounded-full bg-primary/10 text-primary px-2 py-1 text-[10px] font-medium"
          data-testid="step-delay"
          >{{ s.delay }}</span
        >
        <div
          class="max-w-56 rounded-md border border-default/40 bg-elevated px-3 py-2 text-xs space-y-0.5"
        >
          <p class="font-semibold text-default">Step {{ s.number }}</p>
          <p class="text-muted truncate" :title="s.channels" data-testid="step-channels">
            {{ s.channels }}
          </p>
        </div>
      </li>
    </ol>
  </article>
</template>
