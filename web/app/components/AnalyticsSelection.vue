<script setup lang="ts">
import { analyticsMessages } from "~/messages/analytics";
import type { DaySpan } from "~/utils/civilDays";

const props = defineProps<{ workspaceId: string; workspaceSlug: string; query: AnalyticsQuery }>();
const messages = useMessages(analyticsMessages);
const filter = shallowRef<WorkItemExpression>();
const dates = ref<DaySpan>();
const groupBy = ref("");
const segmentBy = ref("");
const presentation = ref<ReportPresentation>("bar");
const selection = computed<AnalyticsQuery>(() => ({
  ...props.query,
  filter: filter.value,
  from: dates.value?.first,
  to: dates.value?.last,
  groupBy: groupBy.value || undefined,
  segmentBy: segmentBy.value || undefined,
}));
const { result, failure, reload } = useAnalytics(props.workspaceId, () => selection.value);
const {
  fields,
  failure: fieldFailure,
  reload: reloadFields,
} = useWorkItemQueryFields(props.workspaceId);
const span = computed(
  () =>
    dates.value ?? (result.value ? { first: result.value.from, last: result.value.to } : undefined),
);

function groupChoices(other: string): Record<string, string> {
  const available =
    fields.value?.filter(({ key }) => key !== other && result.value?.groupFields.includes(key)) ??
    [];
  return Object.fromEntries([
    ["", messages.value.noGrouping],
    ...available.map(({ key, name }) => [key, name]),
  ]);
}

function reset(): void {
  groupBy.value = "";
  segmentBy.value = "";
  filter.value = undefined;
  dates.value = undefined;
}
</script>
<template>
  <div class="space-y-4">
    <div
      v-if="isAccessRefused(failure) || isRefusal(failure, 'VALIDATION_FAILED')"
      class="space-y-2"
    >
      <p role="alert" class="text-sm text-destructive">{{ messages.unavailable }}</p>
      <Button type="button" variant="outline" @click="reset">{{ messages.reset }}</Button>
    </div>
    <LoadFailure v-else-if="failure" :error="failure" @retry="reload()" />
    <p v-else-if="!result" role="status" class="text-sm text-muted-foreground">
      {{ messages.loading }}
    </p>
    <template v-else>
      <LoadFailure v-if="fieldFailure" :error="fieldFailure" @retry="reloadFields" />
      <div class="flex flex-wrap items-end gap-3">
        <SelectField
          v-model="groupBy"
          :name="messages.group"
          :options="groupChoices(segmentBy)"
          class="w-full min-w-0 sm:w-48"
        />
        <SelectField
          v-model="segmentBy"
          :name="messages.segment"
          :options="groupChoices(groupBy)"
          class="w-full min-w-0 sm:w-48"
        />
        <SelectField
          v-model="presentation"
          :name="messages.format"
          :options="messages.formats"
          class="w-full sm:w-48"
        />
      </div>
      <details v-if="span" class="space-y-3">
        <summary class="touch-target w-fit cursor-pointer text-sm font-medium">
          {{ messages.dates }}
        </summary>
        <TimesheetDaysForm :span="span" @submit="dates = $event" />
      </details>
      <details class="space-y-3">
        <summary class="touch-target w-fit cursor-pointer text-sm font-medium">
          {{ messages.filters }}
        </summary>
        <WorkItemFilterBuilder
          v-model="filter"
          :workspace-id="workspaceId"
          :place="{ projectId: query.projectId }"
          :allowed-fields="result.filterFields"
        />
      </details>
      <AnalyticsSave :workspace-id="workspaceId" :query="selection" :presentation="presentation" />
      <AnalyticsReport
        :result="result"
        :presentation="presentation"
        :workspace-slug="workspaceSlug"
      />
    </template>
  </div>
</template>
