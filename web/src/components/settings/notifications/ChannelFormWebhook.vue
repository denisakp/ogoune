<script setup lang="ts">
interface WebhookConfig {
  url: string
  secret?: string
}

interface Props {
  modelValue: WebhookConfig
  fieldErrors?: Record<string, string>
}
const props = withDefaults(defineProps<Props>(), { fieldErrors: () => ({}) })
const emit = defineEmits<{ (e: 'update:modelValue', v: WebhookConfig): void }>()

function update<K extends keyof WebhookConfig>(key: K, value: WebhookConfig[K]) {
  emit('update:modelValue', { ...props.modelValue, [key]: value })
}
</script>

<template>
  <div class="space-y-3">
    <UFormField label="URL" name="config.url" :error="fieldErrors['config.url']">
      <UInput
        class="w-full"
        :model-value="modelValue.url"
        placeholder="https://events.example.com/hook"
        @update:model-value="(v: unknown) => update('url', String(v))"
      />
    </UFormField>
    <UFormField
      label="Signing secret (optional)"
      name="config.secret"
      :error="fieldErrors['config.secret']"
      help="When set, every request carries an X-Ogoune-Signature header: sha256= followed by the HMAC-SHA256 of the body."
    >
      <UInput
        class="w-full"
        type="password"
        autocomplete="new-password"
        :model-value="modelValue.secret ?? ''"
        @update:model-value="(v: unknown) => update('secret', String(v))"
      />
    </UFormField>
    <p class="text-xs text-muted">Ogoune sends a POST with a JSON body.</p>
  </div>
</template>
