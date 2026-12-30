<script setup lang="ts">
import { analyticsMessages } from "~/messages/analytics";

const props = withDefaults(
  defineProps<{
    result: AnalyticsResult;
    workspaceSlug: string;
    presentation?: ReportPresentation;
    compact?: boolean;
  }>(),
  { presentation: "bar" },
);
const messages = useMessages(analyticsMessages);
const { formatCalendarDate, formatDateTime } = useDates();
const { formatDuration } = useDurations();
const elapsed = computed(() => props.result.unit === "seconds");
const isEffort = computed(() => props.result.measure === "effort");
const singleCount = computed(
  () =>
    props.presentation === "number" &&
    props.result.measure === "count" &&
    !props.result.groupBy &&
    !props.result.segmentBy,
);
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
const selectedIndex = computed(
  () => selected.value ?? (props.presentation === "number" ? -1 : points.value.length - 1),
);
const point = computed(() => points.value[selectedIndex.value]);
const series = computed(() =>
  points.value.map((entry) => ({
    name: labelOf(entry),
    value: entry.value,
    display: elapsed.value ? duration(entry.value) : String(entry.value),
  })),
);
watch(
  () => [props.result, props.presentation],
  () => {
    selected.value = undefined;
  },
);
const rows = computed(() =>
  props.result.rows.filter((row) => {
    if (selectedIndex.value === -1) {
      if (isEffort.value) return row.segment !== "estimated";
      if (props.result.measure === "burndown" || props.result.measure === "burnup")
        return row.label === props.result.to;
      return true;
    }
    const target = point.value;
    return (
      target !== undefined &&
      row.label === target.label &&
      row.segment === target.segment &&
      row.groupKey === target.groupKey &&
      row.breakdownKey === target.breakdownKey
    );
  }),
);

function dimension(field: string, value: string): string {
  if (!field) return "";
  if (field === "assignees" && !value) return messages.value.unassigned;
  return value || messages.value.missing;
}

function labelOf(entry: AnalyticsResult["points"][number]): string {
  const { groupBy, segmentBy } = props.result;
  const hasPerson = groupBy === "assignees" || segmentBy === "assignees";
  return (
    [
      dimension(groupBy, entry.group),
      dimension(segmentBy, entry.breakdown),
      props.result.measure === "workload" && hasPerson ? "" : seriesLabel(entry),
    ]
      .filter(Boolean)
      .join(" · ") || messages.value.total
  );
}

function seriesLabel(entry: AnalyticsResult["points"][number]): string {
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
  <div class="grid min-w-0 gap-6" :class="{ 'lg:grid-cols-2': !compact }">
    <section :aria-label="messages.chart" class="min-w-0 space-y-3">
      <div class="flex flex-wrap items-baseline justify-between gap-2 border-b pb-2">
        <h2 class="text-base font-semibold tabular-nums">
          {{ summary }}
        </h2>
        <span class="text-sm text-muted-foreground">{{
          result.closed
            ? messages.closed
            : elapsed || result.measure === "workload" || result.measure === "count"
              ? messages.projectLive
              : messages.live
        }}</span>
      </div>
      <p class="text-sm text-muted-foreground">
        <time :datetime="result.from">{{ formatCalendarDate(result.from) }}</time> –
        <time :datetime="result.to">{{ formatCalendarDate(result.to) }}</time>
      </p>
      <p v-for="notice in notices" :key="notice" class="text-sm text-muted-foreground">
        {{ notice }}
      </p>
      <p v-if="result.groupBy || result.segmentBy" class="text-xs text-muted-foreground">
        {{ messages.sharing }}
      </p>
      <button
        v-if="presentation === 'number' && !singleCount"
        type="button"
        class="touch-target w-full rounded-lg border p-4 text-left hover:bg-muted aria-pressed:bg-muted"
        :aria-pressed="selectedIndex === -1"
        @click="selected = -1"
      >
        <span class="block text-xs font-medium text-muted-foreground">{{ messages.total }}</span>
        <strong class="block text-base font-semibold tabular-nums">{{
          elapsed ? duration(result.total) : result.total
        }}</strong>
      </button>
      <AnalyticsSeries
        v-if="!singleCount"
        :presentation="presentation"
        :points="series"
        :selected="selectedIndex"
        @select="selected = $event"
      />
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
