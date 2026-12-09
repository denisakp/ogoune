<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { createConnectionSchema, rotateTokenSchema } from '@/schemas/cloud.schema'
import { create, providers as fetchProviders, rotate } from '@/services/cloud'
import { ValidationError } from '@/core/errors'
import { cloudErrorMessage } from './cloudMessages'
import type { CloudProvider } from '@/types/cloud'

const props = defineProps<{ mode: 'create' | 'rotate'; connectionId?: string }>()
const emit = defineEmits<{ (e: 'done'): void; (e: 'cancel'): void }>()

const providerList = ref<CloudProvider[]>([])
const provider = ref('')
const name = ref('')
const token = ref('')
const errors = ref<Record<string, string>>({})
const formError = ref('')
const submitting = ref(false)

const permissions = computed(
  () => providerList.value.find((p) => p.id === provider.value)?.permissions ?? '',
)

onMounted(async () => {
  if (props.mode !== 'create') return
  try {
    providerList.value = await fetchProviders()
    if (providerList.value.length === 1) provider.value = providerList.value[0]!.id
  } catch (e) {
    formError.value = cloudErrorMessage(e)
  }
})

async function onSubmit() {
  errors.value = {}
  formError.value = ''
  const parsed =
    props.mode === 'create'
      ? createConnectionSchema.safeParse({
          provider: provider.value,
          name: name.value,
          token: token.value,
        })
      : rotateTokenSchema.safeParse({ token: token.value })
  if (!parsed.success) {
    for (const i of parsed.error.issues) errors.value[String(i.path[0])] ??= i.message
    return
  }
  submitting.value = true
  try {
    if (props.mode === 'create') await create(parsed.data as never)
    else await rotate(props.connectionId ?? '', token.value)
    token.value = '' // never kept after submit, never shown again
    name.value = ''
    emit('done')
  } catch (e) {
    if (e instanceof ValidationError && Object.keys(e.fieldErrors ?? {}).length > 0) {
      for (const [k, v] of Object.entries(e.fieldErrors)) errors.value[k] = v[0] ?? 'Invalid'
    }
    formError.value = cloudErrorMessage(e)
  } finally {
    submitting.value = false
  }
}

defineExpose({ provider, name, token, errors, formError, onSubmit })
</script>

<template>
  <form class="space-y-4" @submit.prevent="onSubmit">
    <template v-if="mode === 'create'">
      <UFormField label="Provider" :error="errors.provider">
        <USelect
          v-model="provider"
          :items="providerList.map((p) => ({ label: p.label, value: p.id }))"
          placeholder="Select a provider"
          class="w-full"
          data-testid="cloud-provider"
        />
        <p v-if="permissions" class="mt-1 text-xs text-muted" data-testid="cloud-permissions">
          {{ permissions }}
        </p>
      </UFormField>
      <UFormField label="Name" :error="errors.name">
        <UInput v-model="name" class="w-full" data-testid="cloud-name" />
      </UFormField>
    </template>
    <UFormField label="API token" :error="errors.token">
      <UInput
        v-model="token"
        type="password"
        autocomplete="off"
        class="w-full"
        data-testid="cloud-token"
      />
    </UFormField>
    <UAlert
      v-if="formError"
      color="error"
      variant="subtle"
      :description="formError"
      data-testid="cloud-form-error"
    />
    <div class="flex justify-end gap-2">
      <UButton variant="ghost" type="button" @click="emit('cancel')">Cancel</UButton>
      <UButton color="primary" type="submit" :loading="submitting" data-testid="cloud-submit">
        {{ mode === 'create' ? 'Connect' : 'Rotate token' }}
      </UButton>
    </div>
  </form>
</template>
