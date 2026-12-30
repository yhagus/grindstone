<script setup lang="ts">
import { analyticsMessages } from "~/messages/analytics";

const props = defineProps<{
  workspaceId: string;
  canExport: boolean;
  workspaceSlug: string;
  reportId: string;
  projects: Record<string, string>;
}>();
const messages = useMessages(analyticsMessages);
const { $api } = useNuxtApp();
const { fields } = useWorkItemQueryFields(props.workspaceId);
const {
  result: view,
  failure,
  reload,
} = useAnalyticsReading(
  props.workspaceId,
  () => props.reportId,
  () =>
    unwrap(
      $api.GET("/api/v1/workspaces/{workspaceId}/reports/{reportId}", {
        params: { path: { workspaceId: props.workspaceId, reportId: props.reportId } },
      }),
    ),
);
const filter = computed(() => view.value?.query.filter && startFilter(view.value.query.filter));
function fieldName(key: string): string | undefined {
  return fields.value?.find((field) => field.key === key)?.name;
}
const details = computed(() => {
  if (!view.value) return "";
  const { query } = view.value;
  const measures: Record<string, string> = messages.value.measures;
  return [
    measures[query.measure],
    query.projectId && (props.projects[query.projectId] ?? messages.value.limited),
    query.groupBy && fieldName(query.groupBy),
    query.segmentBy && fieldName(query.segmentBy),
  ]
    .filter(Boolean)
    .join(" · ");
});
</script>
<template>
  <p
    v-if="isAccessRefused(failure) || isRefusal(failure, 'VALIDATION_FAILED')"
    role="alert"
    class="text-sm text-destructive"
  >
    {{ messages.unavailable }}
  </p>
  <LoadFailure v-else-if="failure" :error="failure" @retry="reload()" />
  <p v-else-if="!view" role="status">{{ messages.loading }}</p>
  <div v-else class="space-y-4">
    <div class="flex flex-wrap items-center gap-2 text-sm">
      <strong class="font-medium wrap-anywhere">{{ details }}</strong>
      <span class="rounded-md bg-muted px-2 py-1 text-xs font-medium">{{
        messages.formats[view.report.presentation]
      }}</span>
      <ReportExportDialog
        v-if="canExport"
        :workspace-id="workspaceId"
        :name="view.report.name"
        :report="{ reportId }"
      />
    </div>
    <WorkItemFilterSummary
      v-if="filter"
      class="text-sm text-muted-foreground"
      :workspace-id="workspaceId"
      :place="{ projectId: view.query.projectId }"
      :filter="filter"
    />
    <AnalyticsReport
      :result="view.result"
      :workspace-slug="workspaceSlug"
      :presentation="view.report.presentation"
    />
  </div>
</template>
