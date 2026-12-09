<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { list, providers as fetchProviders, remove, rename, test } from '@/services/cloud'
import { renameConnectionSchema } from '@/schemas/cloud.schema'
import { useConfirm } from '@/composables/useConfirm'
import ConnectionForm from '@/components/cloud/ConnectionForm.vue'
import ConnectionList from '@/components/cloud/ConnectionList.vue'
import ImportReview from '@/components/cloud/ImportReview.vue'
import { cloudErrorMessage } from '@/components/cloud/cloudMessages'
import type { CloudConnection, CloudProvider } from '@/types/cloud'

const connections = ref<CloudConnection[]>([])
const providerList = ref<CloudProvider[]>([])
const loading = ref(true)
const error = ref('')
const testMessages = ref<Record<string, string>>({})

const createOpen = ref(false)
const rotating = ref<CloudConnection | null>(null)
const renaming = ref<CloudConnection | null>(null)
const renameValue = ref('')
const renameError = ref('')
const importing = ref<CloudConnection | null>(null)

async function reload() {
  loading.value = true
  try {
    ;[connections.value, providerList.value] = await Promise.all([list(), fetchProviders()])
    error.value = ''
  } catch (e) {
    error.value = cloudErrorMessage(e)
  } finally {
    loading.value = false
  }
}

async function onTest(c: CloudConnection) {
  try {
    const r = await test(c.id)
    testMessages.value = { ...testMessages.value, [c.id]: r.message }
  } catch (e) {
    testMessages.value = { ...testMessages.value, [c.id]: cloudErrorMessage(e) }
  }
  await reload()
}

function openRename(c: CloudConnection) {
  renaming.value = c
  renameValue.value = c.name
  renameError.value = ''
}

async function submitRename() {
  const p = renameConnectionSchema.safeParse({ name: renameValue.value })
  if (!p.success) {
    renameError.value = p.error.issues[0]?.message ?? 'Invalid'
    return
  }
  try {
    await rename(renaming.value!.id, p.data.name)
    renaming.value = null
    await reload()
  } catch (e) {
    renameError.value = cloudErrorMessage(e)
  }
}

async function onRemove(c: CloudConnection) {
  const ok = await useConfirm({
    kind: 'destructive',
    title: `Remove connection "${c.name}"?`,
    body: 'The monitors already created from this connection are kept. Only the stored token is deleted.',
    ctaLabel: 'Remove connection',
  })
  if (!ok) return
  try {
    await remove(c.id)
  } catch (e) {
    error.value = cloudErrorMessage(e)
  }
  await reload()
}

async function onCreated() {
  createOpen.value = false
  await reload()
}
async function onRotated() {
  rotating.value = null
  await reload()
}

onMounted(reload)
</script>

<template>
  <div class="space-y-6">
    <header class="flex items-start justify-between gap-4">
      <div>
        <h1 class="text-2xl font-bold text-default">Cloud connections</h1>
        <p class="text-sm text-muted">
          Connect a provider with a read-only token to discover hostnames and import them as
          monitors
        </p>
      </div>
      <UButton
        color="primary"
        icon="i-lucide-plus"
        data-testid="add-connection"
        @click="createOpen = true"
      >
        Add connection
      </UButton>
    </header>

    <UAlert v-if="error" color="error" variant="subtle" :description="error" />
    <USkeleton v-if="loading" class="h-48 w-full" />
    <UEmpty
      v-else-if="connections.length === 0"
      icon="i-lucide-cloud"
      title="No cloud connections yet"
      description="Connect a provider to import its hostnames as monitors."
    >
      <template #actions>
        <UButton color="primary" @click="createOpen = true">Add your first connection</UButton>
      </template>
    </UEmpty>
    <ConnectionList
      v-else
      :connections="connections"
      :providers="providerList"
      :test-messages="testMessages"
      @discover="importing = $event"
      @test="onTest"
      @rotate="rotating = $event"
      @rename="openRename"
      @remove="onRemove"
    />

    <UModal v-model:open="createOpen" title="Add cloud connection">
      <template #body>
        <ConnectionForm
          v-if="createOpen"
          mode="create"
          @done="onCreated"
          @cancel="createOpen = false"
        />
      </template>
    </UModal>

    <UModal
      :open="!!rotating"
      :title="`Rotate token for ${rotating?.name ?? ''}`"
      @update:open="(v: boolean) => !v && (rotating = null)"
    >
      <template #body>
        <ConnectionForm
          v-if="rotating"
          mode="rotate"
          :connection-id="rotating.id"
          @done="onRotated"
          @cancel="rotating = null"
        />
      </template>
    </UModal>

    <UModal
      :open="!!renaming"
      title="Rename connection"
      @update:open="(v: boolean) => !v && (renaming = null)"
    >
      <template #body>
        <UFormField label="Name" :error="renameError">
          <UInput v-model="renameValue" class="w-full" @keydown.enter.prevent="submitRename" />
        </UFormField>
      </template>
      <template #footer>
        <div class="flex w-full justify-end gap-2">
          <UButton variant="ghost" @click="renaming = null">Cancel</UButton>
          <UButton color="primary" @click="submitRename">Rename</UButton>
        </div>
      </template>
    </UModal>

    <UModal
      :open="!!importing"
      :title="`Import from ${importing?.name ?? ''}`"
      :ui="{ content: 'max-w-4xl' }"
      @update:open="(v: boolean) => !v && (importing = null)"
    >
      <template #body>
        <ImportReview v-if="importing" :connection-id="importing.id" @done="importing = null" />
      </template>
    </UModal>
  </div>
</template>
