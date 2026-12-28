<script setup lang="ts">
import { TriangleAlert } from "@lucide/vue";

import { workItemScheduleMessages } from "~/messages/workItemSchedule";
import { workItemTimelineMessages } from "~/messages/workItemTimeline";
import { workItemViewMessages } from "~/messages/workItemViews";
import type {
  WorkItemLayoutControl,
  WorkItemLayoutProps,
  WorkItemPlace,
} from "~/utils/workItemLayouts";

/**
 * The work items of a week, month or quarter as bars, in one row for each value of the field `groupBy`, such as
 * an assignee, with how many there are in each part of the period. Without a field, all are in the row without
 * a value. Key this by `groupBy`.
 */
const props = defineProps<WorkItemLayoutProps>();
const emit = defineEmits<{
  shown: [places: readonly WorkItemPlace[]];
  failed: [error: unknown];
  refused: [fields: readonly string[]];
}>();
defineSlots<{ failure(): unknown }>();

const messages = useMessages(workItemTimelineMessages);
const scheduleTexts = useMessages(workItemScheduleMessages);
const viewTexts = useMessages(workItemViewMessages);
const { preferences } = usePreferences();
const hasLargeTargets = useHasLargeTargets();
const { view, editView, noticeGone } = useWorkItemContext();
const chart = useTemplateRef<WorkItemLayoutControl & { centerDay(day: string): void }>("chart");

const scale = computed(() => TIMELINE_SCALES[view.timelineScale]);
const { today, namedDay, period, title, show, nameDay, step } = useChartPeriod(
  () => scale.value.period,
);

async function goToToday(): Promise<void> {
  await show(today.value);
  await nextTick();
  chart.value?.centerDay(today.value);
}

async function changeScale(timelineScale: TimelineScale): Promise<void> {
  // The present period of one scale can be another one of the other.
  await nameDay(namedDay.value);
  editView({ timelineScale });
}

const { groupBy } = props;
const schedule = useWorkItemSchedule(props.workspaceId, {
  readQuery: () => props.query,
  readRange: () => period.value,
  readFields: () => props.properties?.filter((key) => !isListedProperty(key)) ?? [],
  readGroupBy: () => groupBy,
  onHeldGone: noticeGone,
});
const { isLoading, isStarting, hasMoreDated, datedCount } = schedule;
/** Before that, the first numbers would grow with each answer. Later ones say themselves what is missing. */
const hasLoadedOnce = ref(false);
watch(isLoading, (isStillLoading) => (hasLoadedOnce.value ||= !isStillLoading), {
  immediate: true,
});
const shownProperties = computed(
  () =>
    props.properties ??
    listStandardProperties("timeline", groupBy, props.place.listId !== undefined),
);

const nameResource = groupBy
  ? useGroupNames(props.workspaceId, props.place, groupBy, () =>
      schedule.datedGroups.value.map(({ value }) => value),
    )
  : () => ({ name: viewTexts.value.groupBy.noValue });
const resources = computed(() =>
  schedule.datedGroups.value.map((part) => {
    const items = part.items ?? [];
    const isOrderChosen = view.sorts.length > 0;
    return {
      ...part,
      ...nameResource(part.value, items),
      items: isOrderChosen ? items : sortByStart(items),
    };
  }),
);
const rows = computed(() => {
  const all = {
    items: schedule.dated.value,
    count: datedCount.value,
    hasMore: hasMoreDated.value,
  };
  const parts = splitSpan(period.value, scale.value.column, preferences.value.firstWeekday);
  const leastBarWidth = findLeastBarWidth(hasLargeTargets.value);
  return listTimelineRows(resources.value, all, parts, scale.value, leastBarWidth);
});

defineExpose(passLayoutControl(() => chart.value));
</script>

<template>
  <WorkItemScheduleChart
    v-bind="props"
    ref="chart"
    :schedule="schedule"
    :label="messages.chart"
    :rows="rows"
    :range="period"
    :scale="scale"
    :today="today"
    :start-day="namedDay"
    :go-to="show"
    :shown-properties="shownProperties"
    @shown="emit('shown', $event)"
    @failed="emit('failed', $event)"
    @refused="emit('refused', $event)"
  >
    <template #top>
      <WorkItemPeriodToolbar
        :title="title"
        :texts="messages"
        :scale="view.timelineScale"
        @update:scale="changeScale"
        @step="step"
        @today="goToToday"
      />
      <div class="space-y-1 text-sm">
        <p class="text-muted-foreground">{{ messages.hint }}</p>
        <div role="status">
          <span v-if="isLoading" class="text-muted-foreground">{{ scheduleTexts.loading }}</span>
          <span v-else-if="hasMoreDated" class="flex gap-1 font-medium text-warning">
            <TriangleAlert class="mt-0.5 size-4 shrink-0" aria-hidden="true" />
            {{ messages.incomplete }}
          </span>
        </div>
      </div>
    </template>
    <template #corner>{{ viewTexts.groupBy.title }}</template>
    <template #name="{ row, isStacked, edit, canReschedule }">
      <div
        class="flex min-h-9 items-center gap-2 px-2 py-1"
        :class="isStacked ? 'h-full' : 'sticky'"
        :style="isStacked ? undefined : { top: `${AXIS_HEIGHT}px` }"
      >
        <h4 class="max-h-14 min-w-0 flex-1 overflow-hidden text-sm font-medium">
          <WorkItemGroupName v-if="row.resource" :group="row.resource" />
          <template v-else>{{ messages.all }}</template>
        </h4>
        <template v-if="hasLoadedOnce">
          <WorkItemTimelineItems
            v-if="row.resource"
            :name="row.resource.name"
            :total="isStarting ? undefined : row.allocation.total"
            :bars="row.bars"
            :can-reschedule="canReschedule"
            @edit="edit"
          />
          <p v-else class="shrink-0 pr-5 text-xs font-medium text-muted-foreground tabular-nums">
            {{ isStarting ? messages.unknown : messages.count(row.allocation.total) }}
          </p>
        </template>
      </div>
    </template>
    <template #column="{ row, span }">
      <WorkItemAllocationCount
        v-if="hasLoadedOnce"
        :allocation="isStarting ? undefined : row.allocation"
        :span="span"
      />
    </template>
    <template #failure><slot name="failure" /></template>
  </WorkItemScheduleChart>
</template>
