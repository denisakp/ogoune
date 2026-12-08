<script setup lang="ts">
import { ref, watch } from 'vue'
import { locationSchema } from '@/schemas/location.schema'

interface Props {
  open: boolean
  /** Current name when renaming; empty/undefined when creating. */
  initialName?: string
  title: string
  submitLabel: string
}
const props = defineProps<Props>()
const emit = defineEmits<{
  (e: 'update:open', v: boolean): void
  (e: 'submit', name: string): void
}>()

const name = ref(props.initialName ?? '')
const error = ref('')

watch(
  () => props.open,
  (o) => {
    if (o) {
      name.value = props.initialName ?? ''
      error.value = ''
    }
  },
)

function onSubmit() {
  const r = locationSchema.safeParse({ name: name.value })
  if (!r.success) {
    error.value = r.error.issues[0]?.message ?? 'Invalid'
    return
  }
  error.value = ''
  emit('submit', r.data.name)
}

defineExpose({ name, error, onSubmit })
</script>

<template>
  <UModal :open="open" :title="title" @update:open="emit('update:open', $event)">
    <template #body>
      <UFormField label="Name" :error="error">
        <UInput
          v-model="name"
          placeholder="Paris"
          class="w-full"
          @keydown.enter.prevent="onSubmit"
        />
      </UFormField>
    </template>
    <template #footer>
      <div class="flex justify-end gap-2 w-full">
        <UButton variant="ghost" @click="emit('update:open', false)">Cancel</UButton>
        <UButton color="primary" data-testid="name-submit" @click="onSubmit">
          {{ submitLabel }}
        </UButton>
      </div>
    </template>
  </UModal>
</template>
