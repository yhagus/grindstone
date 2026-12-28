<script setup lang="ts" generic="Row extends ChartRow">
import { useEventListener } from "@vueuse/core";

import { timeChartMessages } from "~/messages/timeChart";
import { workItemScheduleMessages } from "~/messages/workItemSchedule";
import type { DaySpan } from "~/utils/civilDays";
import type { ChartLink, ChartRow, ChartScale, TimeChartControl } from "~/utils/timeChart";
import type { WorkItemLayoutProps, WorkItemPlace } from "~/utils/workItemLayouts";
import type { DateField, ItemDates } from "~/utils/workItemSchedule";

/**
 * A layout over time as a chart, with everything that changes dates there: dragging a bar or one of its ends,
 * keys on a bar, `<WorkItemScheduleEditor>`, and the list of work items without dates. The layout around it
 * loads the schedule, says which rows there are and names them. It exposes the whole `WorkItemLayoutControl`.
 */
const props = defineProps<
  WorkItemLayoutProps & {
    schedule: WorkItemSchedule;
    label: string;
    rows: readonly Row[];
    /** The first and the last day of the chart. */
    range: DaySpan;
    scale: ChartScale;
    today: string;
    /** The day in the middle at the start. */
    startDay: string;
    /** Shows the days around that one. */
    goTo: (day: string) => Promise<void>;
    links?: readonly ChartLink[];
    /** What a card shows of a work item without dates. */
    shownProperties: readonly string[];
    describeBar?: (placeKey: string) => string | undefined;
  }
>();
const emit = defineEmits<{
  shown: [places: readonly WorkItemPlace[]];
  failed: [error: unknown];
  refused: [fields: readonly string[]];
}>();
defineSlots<{
  /** Stands above the chart. */
  top?(): unknown;
  /** Names a row. */
  name(props: {
    row: Row;
    isStacked: boolean;
    /** Opens the control for the dates beside its button. */
    edit: (bar: Row["bars"][number], anchor: HTMLElement) => void;
    canReschedule: (item: WorkItem) => boolean;
    isRefused: (itemId: string) => boolean;
  }): unknown;
  corner?(): unknown;
  /** Says something about the days of a column in a row with `hasColumnTexts`. */
  column?(props: { row: Row; span: DaySpan }): unknown;
  /** Says more about a work item without dates. */
  undated?(props: { item: WorkItem }): unknown;
  failure(): unknown;
}>();

/** Where a work item can be on the page: in the chart, or in the list of those without dates. */
type Region = "chart" | "undated";
/** What the user drags: a work item, by the whole of it or by the end with one of its dates. */
interface Dragged {
  item: WorkItem;
  placeKey: string;
  end: DateField | undefined;
  /** The day that they took it at. Absent for one from the list without dates. */
  grabbedDay: string | undefined;
}
/** What a key does: moves both dates, or only the one of that end. */
interface KeyChange {
  days: number;
  end?: DateField;
}
type DropTarget = { day: string } | { isUndated: true };

/**
 * What an arrow key with Shift changes: both dates, or one of them together with Alt. Control has no part in it,
 * because macOS goes to another desktop with that and an arrow, also with Shift.
 */
const SHIFT_KEYS: Partial<Record<string, KeyChange>> = {
  ArrowLeft: { days: -1 },
  ArrowRight: { days: 1 },
};
const ALT_SHIFT_KEYS: Partial<Record<string, KeyChange>> = {
  ArrowLeft: { days: -1, end: "dueDate" },
  ArrowRight: { days: 1, end: "dueDate" },
  ArrowUp: { days: -1, end: "startDate" },
  ArrowDown: { days: 1, end: "startDate" },
};

const messages = useMessages(timeChartMessages);
const scheduleTexts = useMessages(workItemScheduleMessages);
const { schedule } = props;
const { failure, refusedFields, isLoading } = schedule;
const frame = useTemplateRef("frame");
const chart = useTemplateRef<TimeChartControl>("chart");
const dates = useWorkItemReschedule(props.workspaceId, schedule);
const { reschedule, isWaiting, refusals, saved, canEditDate, canReschedule, canMove } = dates;
const describeDates = useItemDateTexts();
const hasRefusal = (itemId: string): boolean => refusals.has(itemId);
watch(failure, (current) => emit("failed", current));
watch(refusedFields, (fields) => emit("refused", fields));

const undated = computed(() => schedule.undated.value ?? []);
const places = computed((): WorkItemPlace[] => [
  ...props.rows.flatMap(({ bars }) => bars.map(({ placeKey, item }) => ({ key: placeKey, item }))),
  ...undated.value.map((item) => ({ key: toScheduledPlaceKey(item.id), item })),
]);
watch(places, (current) => emit("shown", current), { immediate: true });

// The focus

/** Where the user was last, so that the focus returns there. */
let lastRegion: Region = "chart";
const focusedKey = ref<string>();

function readPlace(
  element: Element | null,
): { key: string | undefined; region: Region } | undefined {
  if (!element || !frame.value?.contains(element)) return undefined;
  const region = element.closest<HTMLElement>("[data-region]")?.dataset.region;
  if (region !== "chart" && region !== "undated") return undefined;
  return { key: element.closest<HTMLElement>("[data-place]")?.dataset.place, region };
}

function followFocus({ target }: FocusEvent): void {
  const place = target instanceof Element ? readPlace(target) : undefined;
  if (!place) return;
  lastRegion = place.region;
  if (place.region === "chart") focusedKey.value = place.key;
  if (!isFollowed(place.key)) stopFollowing();
}

/** Finds the bar at the place, or else another one of the same work item. */
function findBar(placeKey: string): Row["bars"][number] | undefined {
  const itemId = placeKey.slice(placeKey.lastIndexOf("/") + 1);
  const bars = props.rows.flatMap((row) => row.bars);
  return (
    bars.find((bar) => bar.placeKey === placeKey) ?? bars.find((bar) => bar.item.id === itemId)
  );
}

function focusLink(region: Region, placeKey: string, options?: FocusOptions): boolean {
  const mark = region === "chart" ? "[data-bar]" : "";
  const link = frame.value?.querySelector<HTMLElement>(
    `[data-region=${region}] [data-place="${CSS.escape(placeKey)}"]${mark} [data-item-id]`,
  );
  link?.focus(options);
  return link !== null && link !== undefined;
}

/** Brings a bar in sight. The row and the bar are on the page then. */
async function revealBar(placeKey: string): Promise<void> {
  focusedKey.value = placeKey;
  await nextTick();
  chart.value?.revealBar(placeKey);
  await nextTick();
}

async function focusPlace(placeKey: string): Promise<void> {
  const bar = findBar(placeKey);
  if (bar) {
    await revealBar(bar.placeKey);
    if (focusLink("chart", bar.placeKey, { preventScroll: true })) return;
  }
  const itemId = placeKey.slice(placeKey.lastIndexOf("/") + 1);
  if (!focusLink("undated", toScheduledPlaceKey(itemId))) chart.value?.frame?.focus();
}

// The browser takes the focus from a work item that gets another place, or is gone.
watch([() => props.rows, undated], async () => {
  const place = readPlace(document.activeElement);
  if (!place) return;
  await nextTick();
  if (document.activeElement !== document.body || !place.key || isFollowed(place.key)) return;
  await focusPlace(place.key);
});

// The dates

const {
  editor,
  openEditor,
  saveEditor,
  cancelEditor,
  change,
  retry,
  letBe,
  isFollowed,
  stopFollowing,
} = useScheduleChanges<Region>(schedule, dates, {
  isInSight: (span) => hasCommonDay(span, props.range),
  goTo: (day) => props.goTo(day),
  focusPlace,
  readRegion: () => lastRegion,
});

const { pending, press, flush, drop } = useKeyboardDates((item, placeKey, changes) => {
  const isThere = readPlace(document.activeElement)?.key === placeKey;
  if (isThere) void change(item, placeKey, changes, "chart");
  // The user went on, so the focus stays with them.
  else void reschedule(item, changes);
});
// What waits for another answer cannot be sent any more while the page closes.
useEventListener(
  () => (pending.value || isWaiting.value ? window : undefined),
  "beforeunload",
  (event) => {
    flush();
    if (isWaiting.value) event.preventDefault();
  },
);
watch(pending, async (current) => {
  if (current) await revealBar(current.placeKey);
});

/** The dates of the last bar whose presses the user took back. */
const takenBack = shallowRef<ItemDates>();
const pendingText = useSettledText(() => {
  const current = pending.value?.dates ?? takenBack.value;
  return current && describeDates(current);
});

function moveByKey(event: KeyboardEvent, placeKey: string): void {
  const keyChange = (event.altKey ? ALT_SHIFT_KEYS : SHIFT_KEYS)[event.key];
  const bar = findBar(placeKey);
  if (!keyChange || !bar || !event.shiftKey || event.metaKey || event.ctrlKey) return;
  event.preventDefault();
  const { days, end } = keyChange;
  const { item } = bar;
  takenBack.value = undefined;
  if (end ? !canEditDate(item, end) : !canMove(item)) return;
  press(item, placeKey, (from) => (end ? moveEnd(from, end, days) : shiftDates(from, days)));
  const span = pending.value && readDaySpan(pending.value.dates);
  // Beyond the first or the last day, the chart has to go along.
  if (span && !hasCommonDay(span, props.range)) flush();
}

function handleKey(event: KeyboardEvent): void {
  const { target } = event;
  const place = target instanceof HTMLElement ? readPlace(target) : undefined;
  if (!place?.key || !(target instanceof HTMLElement)) return;
  if (event.key === "Escape" && pending.value) {
    // Nothing else closes, such as the open work item.
    event.preventDefault();
    event.stopPropagation();
    takenBack.value = readDates(pending.value.item);
    return drop();
  }
  if (event.key === "F2") {
    event.preventDefault();
    flush();
    const item = places.value.find(({ key }) => key === place.key)?.item;
    return openEditor(item, place.key, target, place.region);
  }
  if (target.closest("[data-bar]")) moveByKey(event, place.key);
}

// Dragging

function findTarget(point: { x: number; y: number }, dragged: Dragged): DropTarget | undefined {
  const { item, end, grabbedDay } = dragged;
  const region = readPlace(document.elementFromPoint(point.x, point.y))?.region;
  if (region === "undated") return grabbedDay && !end ? { isUndated: true } : undefined;
  if (!grabbedDay && readDaySpan(item)) return undefined;
  const day = chart.value?.findDay(point, grabbedDay !== undefined);
  return day ? { day } : undefined;
}

/** What dropping the work item there changes. */
function planDrop({ item, end, grabbedDay }: Dragged, target: DropTarget): ItemDates {
  const stored = readDates(item);
  if ("isUndated" in target) return clearDates(stored);
  if (!grabbedDay) return scheduleOn(target.day, (field) => canEditDate(item, field));
  const days = countDays(grabbedDay, target.day);
  return end ? moveEnd(stored, end, days) : shiftDates(stored, days);
}

const drag = usePointerDrag<Dragged, DropTarget>({
  findTarget,
  onDrop(what, target) {
    const stored = readDates(what.item);
    const changes = findDifferences(stored, { ...stored, ...planDrop(what, target) });
    if (Object.keys(changes).length > 0) void change(what.item, what.placeKey, changes, "chart");
  },
  readScroller(): HTMLElement | null | undefined {
    const scroller = chart.value?.frame;
    const { x, y } = drag.pointer.value;
    // Elsewhere, the page scrolls.
    return scroller?.contains(document.elementFromPoint(x, y)) ? scroller : undefined;
  },
  readCoveredWidth: () => chart.value?.readCoveredWidth() ?? 0,
});
const { dragged, pointer, target: dropTarget } = drag;
const draggedDates = computed(() =>
  dragged.value && dropTarget.value
    ? { ...readDates(dragged.value.item), ...planDrop(dragged.value, dropTarget.value) }
    : undefined,
);
const preview = computed(() => {
  if (dragged.value && dropTarget.value && "day" in dropTarget.value && draggedDates.value) {
    return { itemId: dragged.value.item.id, dates: draggedDates.value };
  }
  return pending.value && { itemId: pending.value.item.id, dates: pending.value.dates };
});

function grabBar(event: PointerEvent, bar: Row["bars"][number], end?: DateField): void {
  flush();
  const grabbedDay = chart.value?.findDay({ x: event.clientX, y: event.clientY }, true);
  if (!grabbedDay) return;
  drag.startDrag(event, { item: bar.item, placeKey: bar.placeKey, end, grabbedDay });
}

function grabUndated(event: PointerEvent, item: WorkItem): void {
  const placeKey = toScheduledPlaceKey(item.id);
  drag.startDrag(event, { item, placeKey, end: undefined, grabbedDay: undefined });
}
// A listener in the template could not promise the browser that it prevents scrolling.
useEventListener(frame, "touchmove", drag.handleTouchMove, { passive: false });

function isLastUndated(placeKey: string): boolean {
  const last = undated.value.at(-1);
  return last !== undefined && toScheduledPlaceKey(last.id) === placeKey;
}

const { checkAgain, replaceItem, forgetItem, holdPlace, loadMoreUndated } = schedule;
defineExpose({
  showFirstPage: checkAgain,
  checkAgain,
  replaceItem,
  forgetItem,
  holdPlace,
  hasMoreAfter: (placeKey: string) => isLastUndated(placeKey) && schedule.hasMoreUndated.value,
  loadMoreAfter: loadMoreUndated,
  revealPlace: async (placeKey: string) => {
    if (findBar(placeKey)) await revealBar(placeKey);
  },
  focusPlace,
  /** Puts a day in the middle of the chart, if it has that. */
  centerDay: (day: string) => chart.value?.centerDay(day),
});
</script>

<template>
  <template v-if="failure">
    <slot v-if="isRefused" name="failure" />
    <LoadFailure v-else :error="failure" @retry="schedule.retry" />
  </template>
  <div
    v-else
    ref="frame"
    class="space-y-3"
    @focusin="followFocus"
    @focusout="flush"
    @keydown="handleKey"
    @contextmenu="drag.handleContextMenu"
  >
    <slot name="top" />
    <div class="grid items-start gap-3 2xl:grid-cols-[minmax(0,1fr)_264px]">
      <div class="min-w-0 space-y-1">
        <TimeChart
          ref="chart"
          data-region="chart"
          :label="label"
          :rows="rows"
          :range="range"
          :scale="scale"
          :today="today"
          :start-day="startDay"
          :links="links"
          :is-loading="isLoading"
          :preview="preview"
          :is-preview-dragged="dragged !== undefined"
          :kept-place="focusedKey"
          :can-move="canMove"
          :can-edit-date="canEditDate"
          :is-refused="hasRefusal"
          :describe-bar="describeBar"
          @grab="grabBar"
        >
          <template #corner><slot name="corner" /></template>
          <template #column="{ row, span }">
            <slot name="column" :row="row" :span="span" />
          </template>
          <template #name="{ row, isStacked }">
            <slot
              name="name"
              :row="row"
              :is-stacked="isStacked"
              :edit="(bar, anchor) => openEditor(bar.item, bar.placeKey, anchor, 'chart')"
              :can-reschedule="canReschedule"
              :is-refused="hasRefusal"
            />
          </template>
        </TimeChart>
        <p aria-hidden="true" class="px-1 text-xs text-muted-foreground max-md:hidden">
          {{ messages.keys }}
        </p>
      </div>
      <WorkItemUndatedList
        data-region="undated"
        class="2xl:max-h-[70vh] 2xl:overflow-y-auto"
        :schedule="schedule"
        :properties="shownProperties"
        :can-reschedule="canReschedule"
        :can-move="canMove"
        :is-refused="hasRefusal"
        :dragged-id="dragged?.item.id"
        :is-drop-target="dropTarget !== undefined && 'isUndated' in dropTarget"
        @grab="grabUndated"
        @edit="(item, anchor) => openEditor(item, toScheduledPlaceKey(item.id), anchor, 'undated')"
        @added="focusPlace(toScheduledPlaceKey($event.id))"
      >
        <template #item="{ item }"><slot name="undated" :item="item" /></template>
      </WorkItemUndatedList>
    </div>
    <WorkItemScheduleRest
      :schedule="schedule"
      @added="focusPlace(toScheduledPlaceKey($event.id))"
    />
    <p role="status" class="sr-only">{{ pendingText }}</p>
    <WorkItemRescheduleNotices
      :refusals="refusals"
      :saved="saved"
      @retry="retry"
      @dismiss="letBe"
    />
    <WorkItemScheduleEditor
      v-if="editor"
      :item="editor.item"
      :can-edit="(field) => editor !== undefined && canEditDate(editor.item, field)"
      :start="editor.start"
      :anchor="editor.anchor"
      @save="saveEditor"
      @cancel="cancelEditor"
    />
    <p
      v-if="dragged"
      aria-hidden="true"
      class="pointer-events-none fixed z-50 max-w-60 rounded-sm border bg-card px-2 py-1 text-xs shadow-menu"
      :style="{ left: `${pointer.x + 12}px`, top: `${pointer.y + 12}px` }"
    >
      <span class="block truncate font-medium">{{ dragged.item.title }}</span>
      <span v-if="draggedDates" class="block text-muted-foreground tabular-nums">{{
        describeDates(draggedDates) ?? scheduleTexts.undated.title
      }}</span>
    </p>
  </div>
</template>
