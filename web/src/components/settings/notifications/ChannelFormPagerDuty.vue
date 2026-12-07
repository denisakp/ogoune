<script setup lang="ts">
interface PagerDutyConfig {
  routing_key?: string
  region: 'us' | 'eu'
  severity: 'critical' | 'error' | 'warning' | 'info'
}

interface Props {
  modelValue: PagerDutyConfig
  fieldErrors?: Record<string, string>
}
const props = withDefaults(defineProps<Props>(), { fieldErrors: () => ({}) })
const emit = defineEmits<{ (e: 'update:modelValue', v: PagerDutyConfig): void }>()

const regions = [
  { label: 'United States', value: 'us' },
  { label: 'Europe', value: 'eu' },
]
const severities = [
  { label: 'Critical', value: 'critical' },
  { label: 'Error', value: 'error' },
  { label: 'Warning', value: 'warning' },
  { label: 'Info', value: 'info' },
]

function update<K extends keyof PagerDutyConfig>(key: K, value: PagerDutyConfig[K]) {
  emit('update:modelValue', { ...props.modelValue, [key]: value })
}
</script>

<template>
  <div class="space-y-3">
    <UFormField
      label="Routing key"
      name="config.routing_key"
      :error="fieldErrors['config.routing_key']"
      help="The integration key of an Events API v2 integration on your PagerDuty service. Send test succeeding means PagerDuty accepted the event; check that the test alert appears in your service."
    >
      <UInput
        class="w-full"
        type="password"
        autocomplete="new-password"
        :model-value="modelValue.routing_key ?? ''"
        @update:model-value="(v: unknown) => update('routing_key', String(v))"
      />
    </UFormField>
    <UFormField
      label="Region"
      name="config.region"
      :error="fieldErrors['config.region']"
      help="Use Europe if your PagerDuty account is on the EU service region."
    >
      <USelect
        class="w-full"
        :items="regions"
        :model-value="modelValue.region"
        @update:model-value="(v: unknown) => update('region', v as PagerDutyConfig['region'])"
      />
    </UFormField>
    <UFormField
      label="Severity"
      name="config.severity"
      :error="fieldErrors['config.severity']"
      help="Severity of the PagerDuty event raised when a monitor goes down."
    >
      <USelect
        class="w-full"
        :items="severities"
        :model-value="modelValue.severity"
        @update:model-value="(v: unknown) => update('severity', v as PagerDutyConfig['severity'])"
      />
    </UFormField>
  </div>
</template>
