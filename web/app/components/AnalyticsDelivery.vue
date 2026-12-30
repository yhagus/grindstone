<script setup lang="ts">
import { analyticsMessages } from "~/messages/analytics";
import { cycleMessages } from "~/messages/cycles";

const props = defineProps<{
  workspaceId: string;
  workspaceSlug: string;
  projectId: string;
  measure: keyof typeof analyticsMessages.en.measures;
}>();
const messages = useMessages(analyticsMessages);
const states = useMessages(cycleMessages);
const { cycles, failure, reload } = useCycles(props.workspaceId, props.projectId);
const cycleId = ref("");
const started = computed(() => cycles.value?.filter((cycle) => cycle.state !== "PLANNED") ?? []);
const options = computed(() =>
  Object.fromEntries(
    started.value.map((cycle) => [cycle.id, `${cycle.name} · ${states.value.states[cycle.state]}`]),
  ),
);
watch(
  started,
  (list) => {
    if (!list.some((cycle) => cycle.id === cycleId.value))
      cycleId.value = list.find((cycle) => cycle.state === "ACTIVE")?.id ?? list.at(-1)?.id ?? "";
  },
  { immediate: true },
);
useLiveReload(props.workspaceId, reload, { isReadAtStart: true });
</script>

<template>
  <LoadFailure v-if="failure" :error="failure" @retry="reload" />
  <p v-else-if="!cycles" role="status">{{ messages.loading }}</p>
  <p v-else-if="!cycleId" class="text-sm text-muted-foreground">{{ messages.noCycles }}</p>
  <template v-else>
    <SelectField
      v-model="cycleId"
      :name="messages.cycle"
      :options="options"
      class="w-full sm:w-56"
    />
    <p class="text-sm text-muted-foreground">{{ messages.descriptions[measure] }}</p>
    <AnalyticsSelection
      :key="cycleId"
      :workspace-id="workspaceId"
      :workspace-slug="workspaceSlug"
      :query="{ projectId, cycleId, measure }"
    />
  </template>
</template>
