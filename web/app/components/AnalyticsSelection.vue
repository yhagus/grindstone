<script setup lang="ts">
import { analyticsMessages } from "~/messages/analytics";
import type { DaySpan } from "~/utils/civilDays";

const props = defineProps<{ workspaceId: string; workspaceSlug: string; query: AnalyticsQuery }>();
const messages = useMessages(analyticsMessages);
const filter = shallowRef<WorkItemExpression>();
const dates = ref<DaySpan>();
const { result, failure, reload } = useAnalytics(props.workspaceId, () => ({
  ...props.query,
  filter: filter.value,
  from: dates.value?.first,
  to: dates.value?.last,
}));
const span = computed(
  () =>
    dates.value ?? (result.value ? { first: result.value.from, last: result.value.to } : undefined),
);
const problems = computed(() => readQueryProblems(failure.value)?.filter);
</script>
<template>
  <div class="space-y-4">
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
        :allowed-fields="result?.filterFields ?? []"
        :problems="problems"
      />
    </details>
    <LoadFailure v-if="failure" :error="failure" @retry="reload()" />
    <p v-else-if="!result" role="status" class="text-sm text-muted-foreground">
      {{ messages.loading }}
    </p>
    <AnalyticsReport v-else :result="result" :workspace-slug="workspaceSlug" />
  </div>
</template>
