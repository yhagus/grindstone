<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import type { components } from "~/generated/api";
import { preferenceMessages } from "~/messages/preferences";
import { timesheetMessages } from "~/messages/timesheets";

/** The timesheet that `query` describes, with its sums, its estimates and its files. */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  query: TimesheetQuery;
  /** What the tables have columns for when the period is long. */
  detail: TimesheetDetail;
  seesOnlyOwn: boolean;
}>();

const messages = useMessages(timesheetMessages);
const preferenceTexts = useMessages(preferenceMessages);
const { formatDateTime } = useDates();
const { formatDuration } = useDurations();
const { explainReport } = useTimesheetRefusals();
const { timesheet, failure, canExport, reload } = useTimesheet(
  props.workspace.id,
  () => props.query,
);

const status = computed(() => {
  if (failure.value) return "";
  if (!timesheet.value) return messages.value.loading;
  const { seconds } = timesheet.value.total;
  return seconds > 0 ? messages.value.total(formatDuration(seconds)) : messages.value.empty;
});
const statusClass = computed(() => {
  if (timesheet.value) return "font-medium";
  return status.value ? "text-muted-foreground" : "sr-only";
});
const refusal = computed(() => explainReport(failure.value));

const columns = computed(() =>
  timesheet.value ? listTimesheetColumns(timesheet.value, props.detail) : [],
);
const people = computed(() => {
  const { people: totals = [], rows = [] } = timesheet.value ?? {};
  const rowsOf = Map.groupBy(rows, ({ person }) => person?.id);
  return totals.map(({ person, time }) => ({
    id: person?.id ?? "deleted",
    name: person?.name ?? messages.value.deletedPerson,
    time,
    parts: (rowsOf.get(person?.id) ?? []).map((row) => ({ ...row.project, time: row.time })),
  }));
});
const projects = computed(() =>
  (timesheet.value?.projects ?? []).map(({ project, time }) => ({ ...project, time, parts: [] })),
);

const isRefreshing = ref(false);
const hasRefreshFailed = ref(false);
watch(timesheet, () => {
  hasRefreshFailed.value = false;
});

async function handleRefresh(): Promise<void> {
  if (isRefreshing.value) return;
  isRefreshing.value = true;
  hasRefreshFailed.value = false;
  const hasAnswer = await reload();
  hasRefreshFailed.value = !hasAnswer;
  isRefreshing.value = false;
}
</script>

<template>
  <div class="space-y-8">
    <div class="space-y-2">
      <p role="status" :class="statusClass">{{ status }}</p>
      <template v-if="timesheet">
        <p class="max-w-3xl text-sm text-muted-foreground">
          {{
            messages.calendar(
              nameTimeZone(timesheet.timeZone),
              preferenceTexts.firstWeekday.options[timesheet.firstWeekday],
            )
          }}
        </p>
        <div class="flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
          <time :datetime="timesheet.generatedAt">
            {{ messages.asOf(formatDateTime(timesheet.generatedAt)) }}
          </time>
          <Button
            type="button"
            variant="outline"
            size="sm"
            class="touch-target aria-disabled:opacity-50"
            :aria-disabled="isRefreshing"
            @click="handleRefresh"
          >
            {{ messages.refresh }}
          </Button>
        </div>
        <p v-if="hasRefreshFailed" role="alert" class="text-sm text-destructive">
          {{ messages.refreshFailed }}
        </p>
      </template>
      <Alert v-else-if="refusal" variant="destructive" class="max-w-3xl">
        <CircleAlert aria-hidden="true" />
        <AlertDescription>{{ refusal }}</AlertDescription>
      </Alert>
      <LoadFailure v-else-if="failure" :error="failure" @retry="reload" />
    </div>

    <template v-if="timesheet && timesheet.total.seconds > 0">
      <TimesheetTable
        :title="messages.byPerson"
        :row-label="messages.table.person"
        :columns="columns"
        :groups="people"
        :total="timesheet.total"
      />
      <TimesheetTable
        :title="messages.byProject"
        :row-label="messages.table.project"
        :columns="columns"
        :groups="projects"
        :total="timesheet.total"
      />
      <TimesheetEstimates
        :slug="workspace.slug"
        :items="timesheet.items"
        :hours-per-day="timesheet.hoursPerDay"
        :sees-only-own="seesOnlyOwn"
      />
    </template>

    <TimesheetExports v-if="canExport" :workspace-id="workspace.id" :query="query" />
  </div>
</template>
