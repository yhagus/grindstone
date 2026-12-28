<script setup lang="ts">
import { useEventListener } from "@vueuse/core";

import { workItemCalendarMessages } from "~/messages/workItemCalendar";
import { workItemScheduleMessages } from "~/messages/workItemSchedule";
import type { WorkItemLayoutProps, WorkItemPlace } from "~/utils/workItemLayouts";
import type { ItemDates } from "~/utils/workItemSchedule";

/**
 * Shows the work items on the days of a month or week, with the ones of the chosen day and those without dates
 * beside them. Dates change by dragging or with `<WorkItemScheduleEditor>`. On a narrow screen, the days only say
 * how many work items they have, and the list of the chosen day has the rest.
 */
const props = defineProps<WorkItemLayoutProps>();
const emit = defineEmits<{
  shown: [places: readonly WorkItemPlace[]];
  failed: [error: unknown];
  refused: [fields: readonly string[]];
}>();
/** Nothing fills `empty`, because work items can be on other days. */
defineSlots<{ failure(): unknown; empty(): unknown }>();

/** Where a work item can be on the page: as a bar, in the list of the chosen day, or in that without dates. */
type Region = "grid" | "day" | "undated";
type DropTarget = { day: string } | { isUndated: true };

const messages = useMessages(workItemCalendarMessages);
const scheduleTexts = useMessages(workItemScheduleMessages);
const route = useRoute();
const { formatWeekdayDate, formatMonth, formatCalendarDate } = useDates();
const { view, noticeGone } = useWorkItemContext();
const hasRoom = useHasSidebar();
const frame = useTemplateRef("frame");

const calendar = useCalendarPeriod();
const { today, period, weeks, range, activeDay } = calendar;
const schedule = useWorkItemSchedule(props.workspaceId, {
  readQuery: () => props.query,
  readRange: () => range.value,
  readFields: () => props.properties?.filter((key) => !isListedProperty(key)) ?? [],
  onHeldGone: noticeGone,
});
const { failure, refusedFields, isLoading, datedCount } = schedule;
const dates = useWorkItemReschedule(props.workspaceId, schedule);
const { refusals, saved, canEditDate, canReschedule, canMove } = dates;
const title = computed(() => {
  const { first, last } = period.value;
  if (view.calendarScale === "month") return formatMonth(first);
  return `${formatCalendarDate(first)} – ${formatCalendarDate(last)}`;
});
watch(failure, (current) => emit("failed", current));
watch(refusedFields, (fields) => emit("refused", fields));

const hasRefusal = (itemId: string): boolean => refusals.has(itemId);
const shownProperties = computed(
  () =>
    props.properties ?? listStandardProperties("calendar", "", props.place.listId !== undefined),
);

const scheduled = computed(() => sortBySpan(schedule.dated.value ?? [], readDaySpan));
const undated = computed(() => schedule.undated.value ?? []);
const itemsOfDay = computed(() => findOnDay(activeDay.value, scheduled.value));
const shownItems = computed(() => [...scheduled.value.map(({ item }) => item), ...undated.value]);
const places = computed(() =>
  shownItems.value.map((item): WorkItemPlace => ({ key: toScheduledPlaceKey(item.id), item })),
);
watch(places, (current) => emit("shown", current), { immediate: true });

function findItem(placeKey: string | undefined): WorkItem | undefined {
  return places.value.find(({ key }) => key === placeKey)?.item;
}

// The focus

/** Where the user was last, so that the focus returns there. */
let lastRegion: Region = "grid";

interface FocusedPlace {
  key: string | undefined;
  region: Region;
}

function readPlace(element: Element | null): FocusedPlace | undefined {
  if (!element || !frame.value?.contains(element)) return undefined;
  const region = element.closest<HTMLElement>("[data-region]")?.dataset.region;
  if (region !== "grid" && region !== "day" && region !== "undated") return undefined;
  return { key: element.closest<HTMLElement>("[data-place]")?.dataset.place, region };
}

function followFocus({ target }: FocusEvent): void {
  const place = target instanceof Element ? readPlace(target) : undefined;
  if (!place) return;
  lastRegion = place.region;
  if (!isFollowed(place.key)) stopFollowing();
}

function focusIn(region: Region, selector: string): boolean {
  const target = frame.value?.querySelector<HTMLElement>(`[data-region=${region}] ${selector}`);
  target?.focus();
  return target !== null && target !== undefined;
}

async function focusDay(day: string): Promise<void> {
  await calendar.goTo(day);
  await nextTick();
  focusIn("grid", `[data-day="${day}"]`);
}

/** Moves the focus to a work item, in the region if it is there, or else where it is now. */
async function focusPlace(placeKey: string, region: Region = lastRegion): Promise<void> {
  const link = `[data-place="${CSS.escape(placeKey)}"] [data-item-id]`;
  const span = scheduled.value.find(({ item }) => toScheduledPlaceKey(item.id) === placeKey)?.span;

  async function focusInDay(): Promise<boolean> {
    if (!span) return false;
    if (!isInSpan(activeDay.value, span)) {
      await calendar.goTo(span.first < range.value.first ? range.value.first : span.first);
    }
    await nextTick();
    return focusIn("day", link);
  }

  if (region === "day" && (await focusInDay())) return;
  if (focusIn("grid", link) || focusIn("undated", link)) return;
  // The day has more than it shows.
  if (await focusInDay()) return;
  focusIn("grid", `[data-day="${activeDay.value}"]`);
}

// The browser takes the focus from a work item that gets another place, or is gone.
watch([scheduled, undated, weeks, activeDay], async () => {
  const { activeElement } = document;
  const place = readPlace(activeElement);
  if (!place) return;
  await nextTick();
  if (document.activeElement !== document.body || !place.key || isFollowed(place.key)) return;
  await focusPlace(place.key, place.region);
});

/** Shows the work items of a day, and goes to one of them. */
async function openDay(day: string, item?: WorkItem): Promise<void> {
  await calendar.goTo(day);
  await nextTick();
  const place = item && `[data-place="${CSS.escape(toScheduledPlaceKey(item.id))}"] [data-item-id]`;
  if (place && focusIn("day", place)) return;
  if (focusIn("day", "[data-item-id]")) return;
  frame.value?.querySelector<HTMLElement>("[data-region=day]")?.focus();
}

function handleKey(event: KeyboardEvent): void {
  const place = event.target instanceof Element ? readPlace(event.target) : undefined;
  if (!place || event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return;
  if (event.key === "F2" && place.key && event.target instanceof HTMLElement) {
    event.preventDefault();
    openEditor(findItem(place.key), place.key, event.target, place.region);
  }
  // While a work item is open, Escape closes that.
  if (event.key === "Escape" && !route.query.item && (place.key || place.region !== "grid")) {
    event.preventDefault();
    void focusDay(activeDay.value);
  }
}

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
  isInSight: (span) => hasCommonDay(span, range.value),
  goTo: calendar.goTo,
  focusPlace,
  readRegion: () => lastRegion,
});

// Dragging

/** The day below the pointer, also below a bar that covers it. */
function findDayAt({ x, y }: { x: number; y: number }): string | undefined {
  const cell = document
    .elementsFromPoint(x, y)
    .find((element) => element.matches("[data-day]") && frame.value?.contains(element));
  return cell instanceof HTMLElement ? cell.dataset.day : undefined;
}

function findTarget(
  point: { x: number; y: number },
  { item }: { item: WorkItem },
): DropTarget | undefined {
  const day = findDayAt(point);
  if (day) return { day };
  const region = readPlace(document.elementFromPoint(point.x, point.y))?.region;
  return region === "undated" && readDaySpan(item) ? { isUndated: true } : undefined;
}

/** What dropping the work item there changes. `grabbedDay` is the one of its days that the user took it at. */
function planDrop(
  { item, grabbedDay }: { item: WorkItem; grabbedDay: string },
  target: DropTarget,
): ItemDates {
  const stored = readDates(item);
  if ("isUndated" in target) return clearDates(stored);
  if (!readDaySpan(stored)) return scheduleOn(target.day, (field) => canEditDate(item, field));
  return shiftDates(stored, countDays(grabbedDay, target.day));
}

const drag = usePointerDrag<{ item: WorkItem; grabbedDay: string }, DropTarget>({
  findTarget,
  onDrop(dragged, target) {
    const { item } = dragged;
    const changes = findDifferences(readDates(item), {
      ...readDates(item),
      ...planDrop(dragged, target),
    });
    if (Object.keys(changes).length === 0) return;
    if ("day" in target) void calendar.goTo(target.day);
    void change(item, toScheduledPlaceKey(item.id), changes, hasRoom.value ? "grid" : "day");
  },
});
const { dragged, pointer, target: dropTarget } = drag;
const markedSpan = computed(() =>
  dragged.value && dropTarget.value
    ? readDaySpan({
        ...readDates(dragged.value.item),
        ...planDrop(dragged.value, dropTarget.value),
      })
    : undefined,
);

function grab(event: PointerEvent, item: WorkItem): void {
  const day = findDayAt({ x: event.clientX, y: event.clientY });
  drag.startDrag(event, { item, grabbedDay: day ?? activeDay.value });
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
  focusPlace: (placeKey: string) => focusPlace(placeKey),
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
    @keydown="handleKey"
    @contextmenu="drag.handleContextMenu"
  >
    <WorkItemPeriodToolbar
      :title="title"
      :texts="messages"
      :scale="view.calendarScale"
      @update:scale="calendar.changeScale"
      @step="calendar.step"
      @today="calendar.goToToday"
    />
    <p role="status" class="min-h-4 text-sm text-muted-foreground">
      {{ isLoading ? scheduleTexts.loading : messages.total(datedCount) }}
    </p>
    <div class="grid items-start gap-3 xl:grid-cols-[minmax(0,1fr)_264px]">
      <WorkItemCalendarGrid
        data-region="grid"
        :label="messages.grid(title)"
        :weeks="weeks"
        :period="period"
        :scale="view.calendarScale"
        :today="today"
        :active-day="activeDay"
        :scheduled="scheduled"
        :has-bars="hasRoom"
        :is-loading="isLoading"
        :can-move="canMove"
        :is-refused="hasRefusal"
        :dragged-id="dragged?.item.id"
        :marked-span="markedSpan"
        @go="focusDay"
        @open="openDay"
        @grab="grab"
      />
      <div class="grid min-w-0 items-start gap-3 md:grid-cols-2 xl:grid-cols-1">
        <WorkItemScheduleList
          data-region="day"
          class="xl:max-h-[26rem] xl:overflow-y-auto"
          :title="formatWeekdayDate(activeDay)"
          :count="itemsOfDay.length"
          :items="itemsOfDay"
          :properties="shownProperties"
          :can-reschedule="canReschedule"
          :can-move="canMove"
          :is-refused="hasRefusal"
          :dragged-id="dragged?.item.id"
          @grab="grab"
          @edit="(item, anchor) => openEditor(item, toScheduledPlaceKey(item.id), anchor, 'day')"
        >
          <p v-if="itemsOfDay.length === 0 && !isLoading" class="p-1 text-sm text-muted-foreground">
            {{ messages.emptyDay }}
          </p>
        </WorkItemScheduleList>
        <WorkItemUndatedList
          data-region="undated"
          :schedule="schedule"
          :properties="shownProperties"
          :can-reschedule="canReschedule"
          :can-move="canMove"
          :is-refused="hasRefusal"
          :dragged-id="dragged?.item.id"
          :is-drop-target="dropTarget !== undefined && 'isUndated' in dropTarget"
          @grab="grab"
          @edit="
            (item, anchor) => openEditor(item, toScheduledPlaceKey(item.id), anchor, 'undated')
          "
          @added="focusPlace(toScheduledPlaceKey($event.id), 'undated')"
        />
      </div>
    </div>
    <WorkItemScheduleRest
      :schedule="schedule"
      @added="focusPlace(toScheduledPlaceKey($event.id), 'grid')"
    />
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
      class="pointer-events-none fixed z-50 max-w-60 -rotate-2 truncate rounded-sm border bg-card px-2 py-1 text-xs font-medium shadow-menu"
      :style="{ left: `${pointer.x + 12}px`, top: `${pointer.y + 12}px` }"
    >
      {{ dragged.item.title }}
    </p>
  </div>
</template>
