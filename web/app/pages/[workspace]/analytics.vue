<script setup lang="ts">
import type { components } from "~/generated/api";
import { analyticsMessages } from "~/messages/analytics";

const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();
const messages = useMessages(analyticsMessages);
const { tree, failure, reload } = useWorkspaceTree();
const measure = ref<keyof typeof analyticsMessages.en.measures>("burndown");
const needsCycle = computed(() =>
  ["burndown", "burnup", "scope_changes", "velocity", "throughput"].includes(measure.value),
);
const projectId = ref("");
const reportId = ref("");
const projects = computed(() =>
  Object.fromEntries(
    (tree.value?.projects ?? []).map((project) => [
      project.id,
      project.name ?? messages.value.limited,
    ]),
  ),
);
watch(
  projects,
  (options) => {
    if (!Object.hasOwn(options, projectId.value)) projectId.value = Object.keys(options)[0] ?? "";
  },
  { immediate: true },
);
useHead({ title: () => messages.value.title });
</script>
<template>
  <div class="space-y-5">
    <div class="space-y-1">
      <h1 class="text-base font-semibold">{{ messages.title }}</h1>
      <p class="text-sm text-muted-foreground">{{ messages.intro }}</p>
    </div>
    <AnalyticsLibrary v-model="reportId" :workspace-id="workspace.id" />
    <SavedAnalytics
      v-if="reportId"
      :key="reportId"
      :workspace-id="workspace.id"
      :workspace-slug="workspace.slug"
      :report-id="reportId"
      :projects="projects"
    />
    <LoadFailure v-else-if="failure" :error="failure" @retry="reload" />
    <p v-else-if="!tree" role="status">{{ messages.loading }}</p>
    <p v-else-if="!projectId" class="text-sm text-muted-foreground">{{ messages.noProjects }}</p>
    <template v-else>
      <div class="flex flex-wrap items-end gap-3">
        <SelectField
          v-model="measure"
          :name="messages.measure"
          :options="messages.measures"
          class="w-full sm:w-56"
        />
        <SelectField
          v-model="projectId"
          :name="messages.project"
          :options="projects"
          class="w-full sm:w-56"
        />
      </div>
      <AnalyticsDelivery
        v-if="needsCycle"
        :key="projectId"
        :workspace-id="props.workspace.id"
        :workspace-slug="workspace.slug"
        :project-id="projectId"
        :measure="measure"
      />
      <template v-else>
        <p class="text-sm text-muted-foreground">{{ messages.descriptions[measure] }}</p>
        <AnalyticsSelection
          :key="projectId"
          :workspace-id="props.workspace.id"
          :workspace-slug="workspace.slug"
          :query="{ projectId, measure }"
        />
      </template>
    </template>
  </div>
</template>
