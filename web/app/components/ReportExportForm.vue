<script setup lang="ts">
import { fileExportMessages } from "~/messages/fileExports";
import { reportExportMessages } from "~/messages/reportExports";
import { timesheetMessages } from "~/messages/timesheets";

const props = defineProps<{ workspaceId: string; report: ReportExportSource }>();
const emit = defineEmits<{ created: [] }>();
const { $api } = useNuxtApp();
const messages = useMessages(reportExportMessages);
const common = useMessages(timesheetMessages);
const files = useMessages(fileExportMessages);
const { describeApiError } = useApiErrorMessages();
const { preferences } = usePreferences();
const { formatDateTime, formatWeekday } = useDates();
const path = { workspaceId: props.workspaceId };
const frequency = ref<"once" | ReportSchedule["frequency"]>("once");
const format = ref<ReportSchedule["format"]>("csv");
const weekday = ref<Weekday>("monday");
const timeOfDay = ref("09:00");
const zone = computed(() => preferences.value.timeZone || readDeviceTimeZone());
const weekdays = computed<Record<string, string>>(() =>
  Object.fromEntries(
    orderWeekdays(preferences.value.firstWeekday).map((day) => [
      day,
      formatWeekday(toWeekdayExample(day), "long"),
    ]),
  ),
);
const {
  state: schedules,
  failure,
  load,
} = usePagedReading<ReportSchedule[]>({
  async read(_shown, noteRequests) {
    noteRequests(1);
    const result = await unwrap(
      $api.GET("/api/v1/workspaces/{workspaceId}/report-schedules", { params: { path } }),
    );
    return result.schedules.filter((s) => hasReportSource(s, props.report));
  },
});
void load();
const { isSubmitting, error, submit } = useFormSubmission(async () => {
  const body = { ...props.report, format: format.value };
  if (frequency.value === "once") {
    await unwrap(
      $api.POST("/api/v1/workspaces/{workspaceId}/report-exports", { params: { path }, body }),
    );
    emit("created");
    return;
  }
  await unwrap(
    $api.POST("/api/v1/workspaces/{workspaceId}/report-schedules", {
      params: { path },
      body: {
        ...body,
        frequency: frequency.value,
        weekday: frequency.value === "weekly" ? weekday.value : undefined,
        timeOfDay: timeOfDay.value,
        timeZone: zone.value,
      },
    }),
  );
  await load();
});
function explain(problem: unknown): string | undefined {
  if (isRefusal(problem, "EXPORT_LIMIT"))
    return frequency.value === "once" ? files.value.limit : messages.value.limit;
  if (isRefusal(problem, "SERVICE_UNAVAILABLE")) return common.value.refused.storageUnavailable;
  if (isAccessRefused(problem)) return messages.value.unavailable;
}
function description(s: ReportSchedule): string {
  const day = s.weekday ? weekdays.value[s.weekday] : messages.value.options.daily;
  return `${common.value.exports.formats[s.format]} · ${day}, ${s.timeOfDay} ${s.timeZone}`;
}
async function pause(schedule: ReportSchedule): Promise<void> {
  await unwrap(
    $api.PATCH("/api/v1/workspaces/{workspaceId}/report-schedules/{scheduleId}", {
      params: { path: { ...path, scheduleId: schedule.id } },
      body: { paused: !schedule.paused },
    }),
  );
  await load();
}
async function remove(scheduleId: string): Promise<void> {
  await unwrap(
    $api.DELETE("/api/v1/workspaces/{workspaceId}/report-schedules/{scheduleId}", {
      params: { path: { ...path, scheduleId } },
    }),
  );
  await load();
}
</script>

<template>
  <form class="space-y-3" @submit.prevent="submit">
    <ChoiceGroup v-model="format" :name="common.exports.format" :options="common.exports.formats" />
    <div class="flex flex-wrap items-end gap-3">
      <SelectField v-model="frequency" :name="messages.frequency" :options="messages.options" />
      <SelectField
        v-if="frequency === 'weekly'"
        v-model="weekday"
        :name="messages.weekday"
        :options="weekdays"
      />
      <TextField
        v-if="frequency !== 'once'"
        v-model="timeOfDay"
        type="time"
        required
        :label="messages.time"
      />
      <Button type="submit" class="touch-target" :disabled="isSubmitting">{{
        frequency === "once" ? common.exports.submit : messages.save
      }}</Button>
    </div>
    <p v-if="frequency !== 'once'" class="text-xs text-muted-foreground">{{ zone }}</p>
    <p v-if="error" role="alert" class="text-destructive">
      {{ explain(error) ?? describeApiError(error) }}
    </p>
  </form>
  <LoadFailure v-if="failure" :error="failure" @retry="load()" />
  <div v-else-if="schedules?.length" class="space-y-2">
    <h3 class="font-medium">{{ messages.schedules }}</h3>
    <ul class="divide-y border-y" aria-live="polite">
      <li v-for="s in schedules" :key="s.id" class="space-y-2 py-3">
        <p class="font-medium wrap-anywhere">{{ description(s) }}</p>
        <p v-if="s.nextAt" class="text-muted-foreground">
          {{ messages.next }} <time :datetime="s.nextAt">{{ formatDateTime(s.nextAt) }}</time>
        </p>
        <p v-else class="text-muted-foreground">{{ messages.paused }}</p>
        <div class="flex flex-wrap gap-2">
          <RowAction
            :label="s.paused ? messages.resume : messages.pause"
            :subject="description(s)"
            :run="() => pause(s)"
            :explain="explain"
          />
          <RowAction
            :label="messages.remove"
            :subject="description(s)"
            :run="() => remove(s.id)"
            :question="messages.confirm"
            :explain="explain"
          />
        </div>
      </li>
    </ul>
  </div>
</template>
