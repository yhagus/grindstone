<script setup lang="ts">
import { TriangleAlert } from "@lucide/vue";

import { workItemGanttMessages } from "~/messages/workItemGantt";
import { workItemScheduleMessages } from "~/messages/workItemSchedule";
import { workItemViewMessages } from "~/messages/workItemViews";
import type { DaySpan } from "~/utils/civilDays";
import type {
  WorkItemLayoutControl,
  WorkItemLayoutProps,
  WorkItemPlace,
} from "~/utils/workItemLayouts";

/**
 * The work items of a month, quarter or year as bars, with the relationships between them that say an order.
 * Dates that contradict one mark it, and nothing else changes by itself. Key this by `groupBy`.
 */
const props = defineProps<WorkItemLayoutProps>();
const emit = defineEmits<{
  shown: [places: readonly WorkItemPlace[]];
  failed: [error: unknown];
  refused: [fields: readonly string[]];
}>();
defineSlots<{ failure(): unknown }>();

const messages = useMessages(workItemGanttMessages);
const scheduleTexts = useMessages(workItemScheduleMessages);
const viewTexts = useMessages(workItemViewMessages);
const { formatMonth, formatCalendarDate } = useDates();
const { preferences } = usePreferences();
const { view, editView, noticeGone } = useWorkItemContext();
const id = useId();
const chart = useTemplateRef<WorkItemLayoutControl & { centerDay(day: string): void }>("chart");

function findPeriodOf(day: string): DaySpan {
  const { period: unit } = CHART_SCALES[view.ganttScale];
  return findUnitSpan(unit, day, preferences.value.firstWeekday);
}
const { today, namedDay, period, show, nameDay } = useShownPeriod(findPeriodOf);
const title = computed(() => {
  const { first, last } = period.value;
  if (view.ganttScale === "day") return formatMonth(first);
  if (view.ganttScale === "month") return first.slice(0, "2026".length);
  return `${formatCalendarDate(first)} – ${formatCalendarDate(last)}`;
});

async function step(direction: -1 | 1): Promise<void> {
  const { first, last } = period.value;
  await show(direction === 1 ? addDays(last, 1) : findPeriodOf(addDays(first, -1)).first);
}

async function goToToday(): Promise<void> {
  await show(today.value);
  await nextTick();
  chart.value?.centerDay(today.value);
}

async function changeScale(scale: GanttScale): Promise<void> {
  // The present period of one scale can be another one of the other.
  await nameDay(namedDay.value);
  editView({ ganttScale: scale });
}

const { groupBy } = props;
const schedule = useWorkItemSchedule(props.workspaceId, {
  readQuery: () => props.query,
  readRange: () => period.value,
  readFields: () => props.properties?.filter((key) => !isListedProperty(key)) ?? [],
  readGroupBy: () => groupBy,
  onHeldGone: noticeGone,
});
const { isLoading, datedCount } = schedule;
const shownProperties = computed(
  () =>
    props.properties ?? listStandardProperties("gantt", groupBy, props.place.listId !== undefined),
);

const nameGroup = groupBy
  ? useGroupNames(props.workspaceId, props.place, groupBy, () =>
      schedule.datedGroups.value.map(({ value }) => value),
    )
  : () => ({ name: "" });
const groups = computed(() =>
  schedule.datedGroups.value.map((part) => {
    const items = part.items ?? [];
    const isOrderChosen = view.sorts.length > 0;
    return {
      ...part,
      ...nameGroup(part.value, items),
      items: isOrderChosen ? items : sortByStart(items),
    };
  }),
);
const rows = computed(() => listGanttRows(groups.value, groupBy !== ""));

const {
  dependencies,
  findDependenciesOf,
  failure: dependencyFailure,
  retry: retryDependencies,
} = useWorkItemDependencies(props.workspaceId, {
  readItems: () => [...(schedule.dated.value ?? []), ...(schedule.undated.value ?? [])],
  readIsLoading: () => isLoading.value,
  readDrawn: () => view.ganttLinks,
});
const links = computed(() => drawDependencies(dependencies.value, groups.value));
const contradictionCount = computed(
  () => dependencies.value.filter(({ isContradicted }) => isContradicted).length,
);

function toDependenciesId(placeKey: string): string {
  return `${id}-dependencies-${placeKey}`;
}
function describeBar(placeKey: string): string | undefined {
  const itemId = placeKey.slice(placeKey.lastIndexOf("/") + 1);
  return findDependenciesOf(itemId).length > 0 ? toDependenciesId(placeKey) : undefined;
}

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
    :scale="view.ganttScale"
    :today="today"
    :start-day="namedDay"
    :go-to="show"
    :links="links"
    :shown-properties="shownProperties"
    :describe-bar="describeBar"
    @shown="emit('shown', $event)"
    @failed="emit('failed', $event)"
    @refused="emit('refused', $event)"
  >
    <template #top>
      <WorkItemPeriodToolbar
        :title="title"
        :texts="messages"
        :scale="view.ganttScale"
        @update:scale="changeScale"
        @step="step"
        @today="goToToday"
      />
      <div class="flex min-h-4 flex-wrap items-center gap-x-4 gap-y-1 text-sm">
        <p role="status" class="text-muted-foreground">
          {{ isLoading ? scheduleTexts.loading : messages.total(datedCount) }}
        </p>
        <p
          v-if="contradictionCount > 0"
          class="inline-flex items-center gap-1 font-medium text-warning"
        >
          <TriangleAlert class="size-4 shrink-0" aria-hidden="true" />
          {{ messages.dependencies.contradictions(contradictionCount) }}
        </p>
      </div>
      <LoadFailure v-if="dependencyFailure" :error="dependencyFailure" @retry="retryDependencies" />
    </template>
    <template #corner>{{ viewTexts.rows.item }}</template>
    <template #name="{ row, isStacked, edit, canReschedule, isRefused }">
      <h4
        v-if="row.kind === 'heading'"
        class="flex h-full items-center gap-2 px-2 text-xs font-medium"
      >
        <WorkItemGroupName :group="row.group" />
        <WorkItemGroupCount :count="row.group.count" />
      </h4>
      <WorkItemGanttName
        v-else
        :item="row.item"
        :place-key="row.placeKey"
        :properties="shownProperties"
        :dependencies="findDependenciesOf(row.item.id)"
        :dependencies-id="toDependenciesId(row.placeKey)"
        :is-stacked="isStacked"
        :can-reschedule="canReschedule(row.item)"
        :is-refused="isRefused(row.item.id)"
        @edit="(anchor) => edit({ placeKey: row.placeKey, item: row.item, lane: 0 }, anchor)"
      />
    </template>
    <template #undated="{ item }">
      <WorkItemDependencies
        v-if="findDependenciesOf(item.id).length > 0"
        :item="item"
        :dependencies="findDependenciesOf(item.id)"
        class="mt-1"
      />
    </template>
    <template #failure><slot name="failure" /></template>
  </WorkItemScheduleChart>
</template>
