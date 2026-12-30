<script setup lang="ts">
import { analyticsMessages } from "~/messages/analytics";

const props = defineProps<{ result: AnalyticsResult; workspaceSlug: string }>();
const messages = useMessages(analyticsMessages);
const { formatCalendarDate, formatDateTime } = useDates();
const { formatDuration } = useDurations();
const elapsed = computed(() => props.result.unit === "seconds");
const isEffort = computed(() => props.result.measure === "effort");
const notices = computed(() =>
  isEffort.value
    ? props.result.points.flatMap(({ label, segment }) => {
        if (segment === "tracking_disabled")
          return [`${label} · ${messages.value.trackingDisabled}`];
        if (segment === "estimation_disabled")
          return [`${label} · ${messages.value.estimationDisabled}`];
        if (segment === "incompatible") return [`${label} · ${messages.value.incompatible}`];
        return [];
      })
    : [],
);
const points = computed(() =>
  isEffort.value
    ? props.result.points.filter(
        ({ segment, value }) =>
          segment === "actual" ||
          segment === "estimated" ||
          (segment === "tracking_disabled" && value > 0),
      )
    : props.result.points,
);
const selected = ref<number>();
const point = computed(() => points.value[selected.value ?? points.value.length - 1]);
const maximum = computed(() => Math.max(1, ...points.value.map((entry) => entry.value)));
const rows = computed(() =>
  props.result.rows.filter(
    (row) => row.label === point.value?.label && row.segment === point.value?.segment,
  ),
);

function labelOf(entry: AnalyticsResult["points"][number]): string {
  if (props.result.measure === "workload") return entry.label || messages.value.unassigned;
  if (props.result.measure === "approval_duration")
    return messages.value.step(entry.label, entry.segment === "rejected");
  if (isEffort.value)
    return `${entry.label} · ${entry.segment === "estimated" ? messages.value.estimated : messages.value.recorded}`;
  const label =
    props.result.measure !== "bottlenecks" && /^\d{4}-\d{2}-\d{2}$/.test(entry.label)
      ? formatCalendarDate(entry.label)
      : entry.label;
  if (entry.segment === "added") return `${label} · ${messages.value.added}`;
  if (entry.segment === "removed") return `${label} · ${messages.value.removed}`;
  return label;
}

function duration(seconds: number): string {
  if (isEffort.value) return formatDuration(seconds);
  const days = Math.floor(seconds / 86400);
  if (!days) return formatDuration(seconds);
  const rest = seconds % 86400;
  const label = messages.value.days(days);
  return rest ? `${label} ${formatDuration(rest)}` : label;
}

const summary = computed(() => {
  const { measure, total } = props.result;
  if (measure === "workload") return messages.value.assignments(total);
  if (isEffort.value) return `${messages.value.recorded} · ${duration(total)}`;
  if (elapsed.value) return messages.value.totalTime(duration(total));
  return measure === "scope_changes" ? messages.value.changes(total) : messages.value.items(total);
});
</script>
<template>
  <div class="grid min-w-0 gap-6 lg:grid-cols-2">
    <section :aria-label="messages.chart" class="min-w-0 space-y-3">
      <div class="flex flex-wrap items-baseline justify-between gap-2 border-b pb-2">
        <h2 class="text-base font-semibold tabular-nums">
          {{ summary }}
        </h2>
        <span class="text-sm text-muted-foreground">{{
          result.closed
            ? messages.closed
            : elapsed || result.measure === "workload"
              ? messages.projectLive
              : messages.live
        }}</span>
      </div>
      <p class="text-sm text-muted-foreground">
        {{ formatCalendarDate(result.from) }} – {{ formatCalendarDate(result.to) }}
      </p>
      <p v-for="notice in notices" :key="notice" class="text-sm text-muted-foreground">
        {{ notice }}
      </p>
      <div class="max-h-80 space-y-1 overflow-auto p-1">
        <button
          v-for="(entry, index) in points"
          :key="index"
          type="button"
          class="grid touch-target w-full grid-cols-[minmax(0,2fr)_minmax(0,3fr)_auto] items-center gap-3 rounded-md px-2 py-1.5 text-left text-sm hover:bg-muted focus-visible:outline-2 aria-pressed:bg-muted"
          :aria-pressed="point === entry"
          @click="selected = index"
        >
          <span class="wrap-anywhere">{{ labelOf(entry) }}</span>
          <span aria-hidden="true" class="h-2 rounded-full bg-muted">
            <span
              class="block h-full rounded-full bg-foreground"
              :style="{ width: `${(100 * entry.value) / maximum}%` }"
            />
          </span>
          <span class="font-medium tabular-nums">{{
            elapsed ? duration(entry.value) : entry.value
          }}</span>
        </button>
      </div>
    </section>
    <section :aria-label="messages.details" class="min-w-0 space-y-3">
      <h2 class="border-b pb-2 text-base font-semibold">{{ messages.details }}</h2>
      <p v-if="point" role="status" class="text-sm text-muted-foreground">
        {{ labelOf(point) }} ·
        {{
          result.measure === "approval_duration"
            ? messages.decisions(rows.length)
            : messages.items(rows.length)
        }}
        <template v-if="elapsed"> · {{ duration(point.value) }}</template>
      </p>
      <p v-if="!rows.length" class="text-sm text-muted-foreground">{{ messages.empty }}</p>
      <ul v-else class="divide-y text-sm">
        <li
          v-for="(row, index) in rows"
          :key="index"
          class="flex flex-wrap items-center justify-between gap-x-3 py-1"
        >
          <NuxtLink
            :to="toWorkItemPath(workspaceSlug, row.key)"
            class="inline-flex touch-target items-center rounded-sm font-medium wrap-anywhere underline-offset-4 hover:underline"
            >{{ nameWorkItem(row) }}</NuxtLink
          >
          <span
            v-if="result.measure === 'workload' && row.effect === 'completed'"
            class="text-xs text-muted-foreground"
            >{{ messages.completed }}</span
          >
          <time
            v-if="result.measure === 'approval_duration' && row.at"
            :datetime="row.at"
            class="text-xs text-muted-foreground"
            >{{ formatDateTime(row.at) }}</time
          >
          <span v-if="elapsed" class="text-sm tabular-nums">{{ duration(row.value) }}</span>
          <span v-if="row.carried" class="text-xs text-muted-foreground">{{
            messages.carried
          }}</span>
        </li>
      </ul>
    </section>
  </div>
</template>
