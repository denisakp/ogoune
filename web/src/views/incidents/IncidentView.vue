<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useToast } from '@nuxt/ui/composables/useToast'
import { useIncidentStore } from '@/stores/incidentStore'
import { acknowledge } from '@/services/incidentService'
import { ConflictError } from '@/core/errors'
import EscalationPanel from '@/components/incidents/EscalationPanel.vue'
import IncidentHeader from '@/components/incidents/IncidentHeader.vue'
import IncidentTimeline from '@/components/incidents/IncidentTimeline.vue'
import DiagnosticsPanel from '@/components/incidents/DiagnosticsPanel.vue'
import HostContextPanel from '@/components/incidents/HostContextPanel.vue'
import IncidentExplanation from '@/components/incidents/IncidentExplanation.vue'
import HostEventsList from '@/components/hosts/HostEventsList.vue'
import CapabilityNotice from '@/components/hosts/CapabilityNotice.vue'
import NotificationsPanel from '@/components/incidents/NotificationsPanel.vue'
import IncidentStatusUpdates from '@/components/incidents/IncidentStatusUpdates.vue'
import type { Incident } from '@/types'

const route = useRoute()
const router = useRouter()
const incidentStore = useIncidentStore()
const toast = useToast()

const incident = ref<Incident | null>(null)
const loading = ref(true)
const acknowledging = ref(false)

async function loadIncident() {
  const id = String(route.params.id)
  loading.value = true
  try {
    const r = await incidentStore.getIncidentById(id)
    incident.value = (r as Incident | undefined) ?? null
  } finally {
    loading.value = false
  }
}

async function onAcknowledge() {
  const id = incident.value?.id
  if (!id || acknowledging.value) return
  acknowledging.value = true
  try {
    incident.value = await acknowledge(id)
  } catch (e) {
    if (e instanceof ConflictError) {
      toast.add({ title: 'This incident is already resolved.', color: 'warning' })
      // Reload in place, without the full page loading state.
      const fresh = await incidentStore.getIncidentById(id)
      if (fresh) incident.value = fresh as Incident
    } else {
      toast.add({
        title: 'Could not acknowledge the incident.',
        description: e instanceof Error ? e.message : undefined,
        color: 'error',
      })
    }
  } finally {
    acknowledging.value = false
  }
}

function onAction(p: { kind: 'back' | 'acknowledge' }) {
  if (p.kind === 'back') {
    router.push('/incidents')
  } else {
    void onAcknowledge()
  }
}

const events = computed(() => incident.value?.event_steps ?? [])
const diagnostics = computed(() => incident.value?.diagnostics ?? null)
const hostContext = computed(() => incident.value?.host_context ?? null)
const hostLink = computed(() => incident.value?.host_link ?? null)
// The panel renders for a context, or for a recorded machine that no longer
// exists -- that absence is a fact to state, not a blank (spec 092).
const showHostPanel = computed(
  () => hostContext.value != null || (hostLink.value != null && !hostLink.value.exists),
)
const explanation = computed(() => incident.value?.explanation ?? null)
const hostEvents = computed(() => incident.value?.host_events ?? [])
// What the host's agent could observe WHEN THE INCIDENT OPENED (spec 093).
// Spoken only when there is host context and nothing in the window: it
// explains an absence, never annotates a presence.
const hostCapabilities = computed(() => incident.value?.host_capabilities ?? null)
const showCapabilityNotice = computed(
  () =>
    hostContext.value != null && hostEvents.value.length === 0 && hostCapabilities.value != null,
)

onMounted(() => {
  void loadIncident()
})

defineExpose({ incident, loadIncident, onAction })
</script>

<template>
  <div class="bg-default text-default min-h-full">
    <div v-if="loading" class="px-6 py-12 text-center text-sm text-muted">Loading…</div>
    <UEmpty
      v-else-if="!incident"
      icon="i-lucide-search-x"
      title="Incident not found"
      description="The incident does not exist or you do not have access."
      :actions="[
        {
          label: 'Back to incidents',
          icon: 'i-lucide-arrow-left',
          color: 'primary',
          to: '/incidents',
        },
      ]"
    />
    <template v-else>
      <IncidentHeader :incident="incident" :acknowledging="acknowledging" @action="onAction" />

      <!-- Above the grid on purpose: the explanation summarises the evidence
           below it, so it has to be read first (spec 091, FR-014). -->
      <IncidentExplanation v-if="explanation" :explanation="explanation" class="mb-5" />

      <div class="grid grid-cols-[1fr_360px] gap-5 items-start">
        <div class="flex flex-col gap-5">
          <div class="bg-default rounded-lg border border-default p-5">
            <h3 class="text-base font-semibold text-highlighted mb-4">Timeline</h3>
            <IncidentTimeline :events="events" :acknowledgement="incident.acknowledgement" />
          </div>
          <EscalationPanel v-if="incident.escalation" :escalation="incident.escalation" />
          <IncidentStatusUpdates v-if="incident" :incident-id="incident.id" />
        </div>

        <div class="flex flex-col gap-5">
          <HostContextPanel v-if="showHostPanel" :context="hostContext" :host-link="hostLink" />
          <HostEventsList v-if="hostEvents.length" :events="hostEvents" />
          <CapabilityNotice
            v-if="showCapabilityNotice && hostCapabilities"
            :capabilities="hostCapabilities"
            variant="incident"
          />
          <DiagnosticsPanel :diagnostics="diagnostics" />
          <NotificationsPanel :events="events" />
        </div>
      </div>
    </template>
  </div>
</template>
