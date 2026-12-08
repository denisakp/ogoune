<script setup lang="ts">
import { computed, ref } from 'vue'

interface Props {
  credential: string
  instanceUrl: string
}
const props = defineProps<Props>()

const copied = ref(false)
const command = computed(
  () =>
    `OGOUNE_URL=${props.instanceUrl} OGOUNE_LOCATION_TOKEN=${props.credential} ogoune-agent probe`,
)

async function copy() {
  try {
    await navigator.clipboard.writeText(props.credential)
    copied.value = true
    setTimeout(() => (copied.value = false), 2000)
  } catch {
    // clipboard unavailable: the value stays visible for manual copy
  }
}

defineExpose({ copy, copied, command })
</script>

<template>
  <div class="space-y-3">
    <UAlert
      color="warning"
      variant="subtle"
      icon="i-lucide-triangle-alert"
      title="Copy this credential now"
      description="It is shown only once. If you lose it, rotate the credential."
    />
    <div class="flex items-center gap-2">
      <code
        class="flex-1 font-mono text-sm break-all rounded-md bg-elevated border border-default px-3 py-2"
        data-testid="location-credential"
      >
        {{ credential }}
      </code>
      <UButton
        :icon="copied ? 'i-lucide-check' : 'i-lucide-copy'"
        color="neutral"
        variant="outline"
        data-testid="copy-credential"
        @click="copy"
      >
        {{ copied ? 'Copied' : 'Copy' }}
      </UButton>
    </div>
    <div class="space-y-1">
      <p class="text-xs text-muted">Run the probe on the remote machine:</p>
      <code
        class="block font-mono text-xs break-all rounded-md bg-elevated border border-default px-3 py-2"
        data-testid="location-command"
      >
        {{ command }}
      </code>
    </div>
  </div>
</template>
