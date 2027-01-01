<script setup lang="ts">
/**
 * Escalation policy form modal.
 * Spec 059 US5 / FR-024 — name + scope discriminated + steps editor (1..5).
 */
import { computed, ref, watch } from 'vue'
import { fetchComponents } from '@/services/componentService'
import { fetchTags } from '@/services/tagService'
import type { Component, NotificationChannel, Tag } from '@/types'
import {
  escalationPolicySchema,
  emptyPolicy,
  emptyStep,
  type EscalationPolicyInput,
  type EscalationStepInput,
} from '@/schemas/escalation-policy.schema'

interface Props {
  open: boolean
  initial?: EscalationPolicyInput & { id?: string }
  channels: Pick<NotificationChannel, 'id' | 'name' | 'disabled_at'>[]
}
const props = defineProps<Props>()
const emit = defineEmits<{
  (e: 'update:open', v: boolean): void
  (e: 'submit', v: EscalationPolicyInput): void
}>()

const policy = ref<EscalationPolicyInput>(props.initial ? { ...props.initial } : emptyPolicy())
const fieldError = ref<Record<string, string>>({})
const submitting = ref(false)

// Also on opening: edits dropped with Cancel must not come back.
watch([() => props.initial, () => props.open], ([v]) => {
  policy.value = v ? { ...v } : emptyPolicy()
  fieldError.value = {}
})

// null until loaded: a saved value is only called deleted once the list is known.
const components = ref<Component[] | null>(null)
const tags = ref<Tag[] | null>(null)
const scopeLoadError = ref<string>()

async function loadScopeOptions() {
  scopeLoadError.value = undefined
  const [c, t] = await Promise.allSettled([fetchComponents(), fetchTags()])
  if (c.status === 'fulfilled') components.value = c.value
  if (t.status === 'fulfilled') tags.value = t.value
  if (c.status === 'rejected' || t.status === 'rejected') {
    scopeLoadError.value = 'Could not load components and tags. Close the form and try again.'
  }
}

watch(
  () => props.open,
  (open) => {
    if (open) void loadScopeOptions()
  },
  { immediate: true },
)

// Tag policies may have been saved with the tag name: switch them to its identifier.
watch(
  [() => policy.value.scope, tags],
  ([scope, known]) => {
    if (scope.kind !== 'tag' || !known || known.some((t) => t.id === scope.value)) return
    const byName = known.find((t) => t.name === scope.value)
    if (byName) policy.value.scope = { kind: 'tag', value: byName.id }
  },
  { immediate: true },
)

const scopeKinds = [
  { label: 'Component', value: 'component' as const },
  { label: 'Tag', value: 'tag' as const },
]

const scopeItems = computed(() => {
  const { kind, value } = policy.value.scope
  const known = kind === 'component' ? components.value : tags.value
  const items = (known ?? []).map((x) => ({ label: x.name, value: x.id }))
  if (value && !items.some((x) => x.value === value)) {
    const noun = kind === 'component' ? 'component' : 'tag'
    const label = known ? `Deleted ${noun} (${value})` : `Unknown ${noun} (${value})`
    items.push({ label, value })
  }
  return items
})

function setScopeKind(kind: 'component' | 'tag') {
  if (kind !== policy.value.scope.kind) policy.value.scope = { kind, value: '' }
}

function setScopeValue(value: string) {
  policy.value.scope = { kind: policy.value.scope.kind, value }
}

function channelItems(selected: string[]) {
  const items = props.channels.map((c) => ({
    label: c.disabled_at ? `${c.name} (disabled)` : c.name,
    value: c.id,
    icon: c.disabled_at ? 'i-lucide-bell-off' : undefined,
  }))
  const missing = selected
    .filter((id) => !items.some((x) => x.value === id))
    .map((id) => ({ label: `Deleted channel (${id})`, value: id, icon: 'i-lucide-circle-x' }))
  return [...items, ...missing]
}

function addStep() {
  if (policy.value.steps.length >= 5) return
  policy.value.steps = [...policy.value.steps, emptyStep()]
}

function removeStep(i: number) {
  if (policy.value.steps.length <= 1) return
  policy.value.steps = policy.value.steps.filter((_, idx) => idx !== i)
}

function updateStep<K extends keyof EscalationStepInput>(
  i: number,
  k: K,
  v: EscalationStepInput[K],
) {
  policy.value.steps = policy.value.steps.map((s, idx) => (idx === i ? { ...s, [k]: v } : s))
}

function onSubmit() {
  const r = escalationPolicySchema.safeParse(policy.value)
  if (!r.success) {
    const errs: Record<string, string> = {}
    for (const issue of r.error.issues) errs[issue.path.join('.')] = issue.message
    fieldError.value = errs
    return
  }
  submitting.value = true
  try {
    emit('submit', r.data)
  } finally {
    submitting.value = false
  }
}

function close() {
  emit('update:open', false)
}

defineExpose({ policy, fieldError, addStep, removeStep, updateStep, onSubmit })
</script>

<template>
  <UModal
    :open="open"
    :title="initial?.id ? 'Edit escalation policy' : 'New escalation policy'"
    :description="
      initial?.id
        ? 'Adjust scope or escalation steps.'
        : 'Define who gets paged, when, and via which channels.'
    "
    :ui="{
      content: 'sm:max-w-2xl !bg-white dark:!bg-gray-900 !divide-y-0',
      header: '!border-b-0',
      body: '!bg-white dark:!bg-gray-900 !border-y-0',
      footer: '!border-t-0',
    }"
    @update:open="emit('update:open', $event)"
  >
    <template #body>
      <div class="space-y-5 bg-white dark:bg-gray-900 relative isolate">
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <UFormField label="Name" required :error="fieldError['name']" class="md:col-span-2">
            <UInput v-model="policy.name" placeholder="Critical infra" class="w-full" />
          </UFormField>
          <UFormField label="Scope" :error="fieldError['scope.kind']">
            <USelect
              :model-value="policy.scope.kind"
              :items="scopeKinds"
              class="w-full"
              @update:model-value="setScopeKind"
            />
          </UFormField>
          <UFormField
            :label="policy.scope.kind === 'component' ? 'Component' : 'Tag'"
            :error="fieldError['scope.value'] ?? scopeLoadError"
          >
            <USelectMenu
              :key="policy.scope.kind"
              data-testid="scope-value"
              :aria-label="policy.scope.kind === 'component' ? 'Component' : 'Tag'"
              :model-value="policy.scope.value || undefined"
              :items="scopeItems"
              value-key="value"
              :placeholder="`Select a ${policy.scope.kind}`"
              class="w-full"
              @update:model-value="setScopeValue"
            />
          </UFormField>
        </div>

        <UCheckbox v-model="policy.is_active" label="Active" />

        <div class="rounded-md border border-default/60 bg-default p-4 space-y-3">
          <div class="flex items-center justify-between">
            <h3 class="text-xs font-semibold text-muted uppercase tracking-wide">
              Escalation steps
            </h3>
            <UButton
              size="xs"
              variant="ghost"
              icon="i-lucide-plus"
              :disabled="policy.steps.length >= 5"
              @click="addStep"
            >
              Add step
            </UButton>
          </div>

          <ul class="space-y-3">
            <li
              v-for="(s, i) in policy.steps"
              :key="i"
              class="rounded-md border border-default bg-default p-3 space-y-3"
            >
              <div class="flex items-center justify-between">
                <span class="text-xs font-semibold text-default">Step {{ i + 1 }}</span>
                <UButton
                  v-if="policy.steps.length > 1"
                  size="xs"
                  color="error"
                  variant="ghost"
                  icon="i-lucide-trash-2"
                  :aria-label="`Remove step ${i + 1}`"
                  @click="removeStep(i)"
                />
              </div>
              <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                <UFormField label="Delay (min)" :error="fieldError[`steps.${i}.delay_minutes`]">
                  <UInput
                    type="number"
                    :model-value="s.delay_minutes"
                    :min="1"
                    :max="1440"
                    class="w-full"
                    @update:model-value="
                      (v: string | number) => updateStep(i, 'delay_minutes', Number(v))
                    "
                  />
                </UFormField>
                <UFormField label="Channels" :error="fieldError[`steps.${i}.channel_ids`]">
                  <USelectMenu
                    :data-testid="`step-${i}-channels`"
                    :aria-label="`Channels for step ${i + 1}`"
                    :model-value="s.channel_ids"
                    multiple
                    :items="channelItems(s.channel_ids)"
                    value-key="value"
                    placeholder="Select channels"
                    class="w-full"
                    @update:model-value="(v: string[]) => updateStep(i, 'channel_ids', v)"
                  />
                </UFormField>
              </div>
            </li>
          </ul>
        </div>
      </div>
    </template>

    <template #footer>
      <div class="flex justify-end gap-2 w-full">
        <UButton variant="ghost" @click="close">Cancel</UButton>
        <UButton color="primary" :loading="submitting" @click="onSubmit">Save</UButton>
      </div>
    </template>
  </UModal>
</template>
