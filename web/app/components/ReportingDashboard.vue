<script setup lang="ts">
import { Pencil, Trash2 } from "@lucide/vue";

import { reportingDashboardMessages } from "~/messages/reportingDashboards";

const props = defineProps<{
  workspaceId: string;
  canExport: boolean;
  workspaceSlug: string;
  dashboardId: string;
  projects: Record<string, string>;
}>();
const messages = useMessages(reportingDashboardMessages);
const { $api } = useNuxtApp();
const router = useRouter();
const { describeApiError } = useApiErrorMessages();
const params = { path: { workspaceId: props.workspaceId, dashboardId: props.dashboardId } };
const {
  result: view,
  failure,
  reload,
} = useAnalyticsReading(
  props.workspaceId,
  () => props.dashboardId,
  () =>
    unwrap(
      $api.GET("/api/v1/workspaces/{workspaceId}/reporting-dashboards/{dashboardId}", { params }),
    ),
);
const editing = ref(false);
const confirming = ref(false);
const removing = ref(false);
const problem = shallowRef<unknown>();
async function remove(): Promise<void> {
  removing.value = true;
  try {
    await unwrap(
      $api.DELETE("/api/v1/workspaces/{workspaceId}/reporting-dashboards/{dashboardId}", {
        params,
      }),
    );
    await router.replace({ query: { dashboard: "list" } });
  } catch (error) {
    problem.value = error;
  } finally {
    removing.value = false;
  }
}
async function saved(): Promise<void> {
  await reload();
  editing.value = false;
}
</script>

<template>
  <LoadFailure v-if="failure" :error="failure" @retry="reload()" />
  <p v-else-if="!view" role="status" class="text-sm text-muted-foreground">
    {{ messages.loading }}
  </p>
  <div v-else-if="!editing || !view.dashboard.canEdit" class="space-y-4">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <div class="min-w-0 space-y-1">
        <h2 class="text-base font-semibold wrap-anywhere">{{ view.dashboard.name }}</h2>
        <p class="text-xs wrap-anywhere text-muted-foreground">
          {{ messages.scopes[view.dashboard.scope]
          }}<template v-if="view.dashboard.projectId && projects[view.dashboard.projectId]">
            · {{ projects[view.dashboard.projectId] }}</template
          >
        </p>
      </div>
      <div v-if="view.dashboard.canEdit" class="flex flex-wrap gap-2">
        <template v-if="confirming">
          <Button class="touch-target" variant="destructive" :disabled="removing" @click="remove">{{
            messages.confirm
          }}</Button>
          <Button
            class="touch-target"
            variant="outline"
            :disabled="removing"
            @click="confirming = false"
            >{{ messages.cancel }}</Button
          >
        </template>
        <template v-else>
          <Button class="touch-target" variant="outline" @click="editing = true"
            ><Pencil aria-hidden="true" />{{ messages.edit }}</Button
          >
          <Button
            class="touch-target"
            variant="ghost"
            size="icon"
            :aria-label="messages.remove"
            :title="messages.remove"
            @click="confirming = true"
            ><Trash2 aria-hidden="true"
          /></Button>
        </template>
      </div>
    </div>
    <p v-if="problem" role="alert" class="text-sm text-destructive">
      {{ describeApiError(problem) }}
    </p>
    <p v-if="!view.widgets.length" class="text-sm text-muted-foreground">
      {{ messages.emptyLayout }}
    </p>
    <div v-else class="grid grid-cols-1 items-start gap-4 lg:grid-cols-2">
      <article
        v-for="widget in view.widgets"
        :key="widget.id"
        :aria-label="widget.name || messages.unavailable"
        class="min-w-0 space-y-4 rounded-xl border bg-background p-4"
        :class="{ 'lg:col-span-2': widget.width === 2 }"
      >
        <div class="flex flex-wrap items-center justify-between gap-2">
          <h3 class="text-sm font-semibold wrap-anywhere">
            {{ widget.name || messages.unavailable }}
          </h3>
          <ReportExportDialog
            v-if="canExport && widget.result"
            :workspace-id="workspaceId"
            :name="widget.name"
            :report="{ dashboardId, widgetId: widget.id }"
          />
        </div>
        <AnalyticsReport
          v-if="widget.result"
          :result="widget.result"
          :presentation="widget.presentation"
          :workspace-slug="workspaceSlug"
          :compact="widget.width === 1"
        />
      </article>
    </div>
  </div>
  <ReportingDashboardEditor
    v-if="editing"
    v-show="view?.dashboard.canEdit"
    :workspace-id="workspaceId"
    :projects="projects"
    :view="view"
    @cancel="editing = false"
    @saved="saved"
  />
</template>
