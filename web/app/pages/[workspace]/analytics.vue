<script setup lang="ts">
import type { components } from "~/generated/api";
import { analyticsMessages } from "~/messages/analytics";
import { reportingDashboardMessages } from "~/messages/reportingDashboards";

const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();
const { can } = useWorkspacePermissions(() => props.workspace);
const messages = useMessages(analyticsMessages);
const dashboards = useMessages(reportingDashboardMessages);
const route = useRoute();
const dashboard = computed(() =>
  typeof route.query.dashboard === "string" ? route.query.dashboard : "",
);
const { tree, failure, reload } = useWorkspaceTree();
const shareableProjects = computed<Record<string, string>>(() =>
  Object.fromEntries(
    (tree.value?.projects ?? []).flatMap((project) =>
      project.name ? [[project.id, project.name] as const] : [],
    ),
  ),
);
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
useHead({ title: () => (dashboard.value ? dashboards.value.title : messages.value.title) });
</script>
<template>
  <div class="space-y-5">
    <div class="space-y-2">
      <h1 class="text-base font-semibold">{{ messages.title }}</h1>
      <nav
        :aria-label="messages.title"
        class="flex gap-4 border-b text-xs font-semibold text-muted-foreground"
      >
        <NuxtLink
          :to="{ query: {} }"
          class="inline-flex touch-target items-center border-b-2 py-2 hover:text-foreground"
          :class="dashboard ? 'border-transparent' : 'border-foreground text-foreground'"
          >{{ dashboards.reports }}</NuxtLink
        >
        <NuxtLink
          :to="{ query: { dashboard: 'list' } }"
          class="inline-flex touch-target items-center border-b-2 py-2 hover:text-foreground"
          :class="dashboard ? 'border-foreground text-foreground' : 'border-transparent'"
          >{{ dashboards.title }}</NuxtLink
        >
      </nav>
    </div>
    <ReportingDashboardList
      v-if="dashboard === 'list'"
      :workspace-id="workspace.id"
      :projects="shareableProjects"
    />
    <ReportingDashboardEditor
      v-else-if="dashboard === 'new'"
      :workspace-id="workspace.id"
      :projects="shareableProjects"
    />
    <ReportingDashboard
      v-else-if="dashboard"
      :key="dashboard"
      :workspace-id="workspace.id"
      :workspace-slug="workspace.slug"
      :can-export="can('work_item.export')"
      :dashboard-id="dashboard"
      :projects="shareableProjects"
    />
    <template v-else>
      <p class="text-sm text-muted-foreground">{{ messages.intro }}</p>
      <AnalyticsLibrary v-model="reportId" :workspace-id="workspace.id" />
      <SavedAnalytics
        v-if="reportId"
        :key="reportId"
        :workspace-id="workspace.id"
        :workspace-slug="workspace.slug"
        :can-export="can('work_item.export')"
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
    </template>
  </div>
</template>
