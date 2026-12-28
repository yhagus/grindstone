<script setup lang="ts" generic="Row extends ChartRow">
import { timeChartMessages } from "~/messages/timeChart";
import type { DaySpan } from "~/utils/civilDays";
import type { ChartLink, ChartRow, ChartScale } from "~/utils/timeChart";
import type { DateField, ItemDates } from "~/utils/workItemSchedule";

/**
 * Rows with work items as bars over days, which scrolls by itself in both directions. The days and the names of
 * the rows stay in sight, and only what is near the screen is on the page. The rows are up to the layout: it
 * says what stands in each and names it with the slot `name`. On a narrow screen, that stands above the bars.
 * `<WorkItemScheduleChart>` is around it, and changes dates.
 */
const props = defineProps<{
  label: string;
  rows: readonly Row[];
  /** The first and the last day of the chart. */
  range: DaySpan;
  scale: ChartScale;
  today: string;
  /** The day in the middle at the start, and whenever the chart gets other days. */
  startDay: string;
  links?: readonly ChartLink[];
  isLoading: boolean;
  /** Other dates than those of the work item, while the user moves it. Without a bar, only its days are marked. */
  preview?: { itemId: string; dates: ItemDates };
  isPreviewDragged?: boolean;
  /** The place that stays on the page wherever the user scrolls. */
  keptPlace?: string;
  canMove: (item: WorkItem) => boolean;
  canEditDate: (item: WorkItem, field: DateField) => boolean;
  isRefused: (itemId: string) => boolean;
  /** The ID of an element that says more about a bar. */
  describeBar?: (placeKey: string) => string | undefined;
}>();
const emit = defineEmits<{
  /** The press on a bar, or on the handle of one of its dates. */
  grab: [event: PointerEvent, bar: Row["bars"][number], end?: DateField];
}>();
defineSlots<{
  /** Names a row. `isStacked` says that it stands above the bars and has their whole width. */
  name(props: { row: Row; isStacked: boolean }): unknown;
  /** Stands above the names, beside the days. */
  corner?(): unknown;
  /** Says something about the days of a column in a row with `hasColumnTexts`. */
  column?(props: { row: Row; span: DaySpan }): unknown;
}>();

const id = useId();
const messages = useMessages(timeChartMessages);
const { formatMonth, formatShortMonth } = useDates();
const { preferences } = usePreferences();
const { select } = useWorkItemContext();
const frame = useTemplateRef("frame");

const previewSpan = computed(() => props.preview && readDaySpan(props.preview.dates));
const { shownRows, shownDays, sizes, barPlaces, isNear, revealBar, centerDay, findDay } =
  useTimeChartWindow<Row>(frame, {
    readRows: () => props.rows,
    readRange: () => props.range,
    readScale: () => props.scale,
    readSpan: ({ item }) =>
      item.id === props.preview?.itemId ? previewSpan.value : readDaySpan(item),
    readKeptPlaces: () => [props.keptPlace],
  });

function placeSpan(span: DaySpan): { left: string; width: string } {
  const { left, right } = placeDays(span, props.range, sizes.value.dayWidth);
  return { left: `${left}px`, width: `${right - left}px` };
}

/** The parts of the axis near the screen. */
function listParts(unit: "column" | "heading"): DaySpan[] {
  const parts = splitSpan(props.range, props.scale[unit], preferences.value.firstWeekday);
  return parts.filter((part) => hasCommonDay(part, shownDays.value));
}
const headings = computed(() =>
  listParts("heading").map((span) => ({
    span,
    name: props.scale.heading === "year" ? span.first.slice(0, 4) : formatMonth(span.first),
  })),
);
const columns = computed(() =>
  listParts("column").map((span) => ({
    span,
    name:
      props.scale.column === "month"
        ? formatShortMonth(span.first)
        : String(Number(span.first.slice(-2))),
    isPresent: isInSpan(props.today, span),
  })),
);
const todayPlace = computed(() =>
  isInSpan(props.today, props.range)
    ? placeSpan({ first: props.today, last: props.today })
    : undefined,
);
const previewPlace = computed(() =>
  previewSpan.value && hasCommonDay(previewSpan.value, props.range)
    ? placeSpan(previewSpan.value)
    : undefined,
);

const shownBars = computed(() =>
  shownRows.value.map((line) => ({
    ...line,
    bars: line.row.bars.flatMap((bar: Row["bars"][number]) => {
      const place = barPlaces.value.get(bar.placeKey);
      if (!place) return [];
      const isKept = bar.placeKey === props.keptPlace || bar.item.id === props.preview?.itemId;
      const isShown = isNear({ ...place, bottom: place.top + place.height });
      return isKept || isShown ? { bar, place } : [];
    }),
  })),
);
const shownLinks = computed(() =>
  (props.links ?? []).flatMap((link) => {
    const from = barPlaces.value.get(link.fromPlace);
    const to = barPlaces.value.get(link.toPlace);
    if (!from || !to) return [];
    const isShown = isNear({
      left: Math.min(from.right, to.left),
      right: Math.max(from.right, to.left),
      top: Math.min(from.top, to.top),
      bottom: Math.max(from.top + from.height, to.top + to.height),
    });
    return isShown ? { ...link, path: drawLink(from, to) } : [];
  }),
);

const hasSize = computed(() => sizes.value.visibleWidth > 0);
watch(
  [
    () => props.startDay,
    () => props.range.first,
    () => props.range.last,
    () => props.scale,
    hasSize,
  ],
  () => centerDay(props.startDay),
  { flush: "post" },
);

defineExpose({
  frame,
  revealBar,
  centerDay,
  findDay,
  readCoveredWidth: () => sizes.value.nameWidth,
});
</script>

<template>
  <div
    ref="frame"
    role="region"
    tabindex="-1"
    :aria-label="label"
    :aria-describedby="`${id}-keys`"
    :aria-busy="isLoading"
    class="relative isolate max-h-[70vh] min-h-40 overflow-auto rounded-lg border bg-background outline-none [overflow-anchor:none]"
    :style="{
      '--name-width': `${sizes.nameWidth}px`,
      scrollPaddingLeft: `${sizes.nameWidth}px`,
      scrollPaddingTop: `${AXIS_HEIGHT}px`,
    }"
  >
    <p :id="`${id}-keys`" class="sr-only">{{ messages.keys }}</p>
    <div :style="{ width: `${sizes.nameWidth + sizes.daysWidth}px` }">
      <div class="sticky top-0 z-30 flex border-b bg-background text-xs text-muted-foreground">
        <div
          v-if="!sizes.isStacked"
          class="sticky left-0 z-10 flex shrink-0 items-end border-r bg-background px-2 pb-1 font-medium"
          :style="{ width: `${sizes.nameWidth}px` }"
        >
          <slot name="corner" />
        </div>
        <div
          aria-hidden="true"
          class="relative shrink-0"
          :style="{ width: `${sizes.daysWidth}px`, height: `${AXIS_HEIGHT}px` }"
        >
          <div
            v-for="{ span, name } in headings"
            :key="`heading-${span.first}`"
            class="absolute top-0 h-6 border-l border-border"
            :style="placeSpan(span)"
          >
            <span
              class="sticky inline-block max-w-full truncate px-1.5 leading-6 font-medium text-foreground"
              :style="{ left: `${sizes.nameWidth}px` }"
              >{{ name }}</span
            >
          </div>
          <time
            v-for="{ span, name, isPresent } in columns"
            :key="span.first"
            :datetime="span.first"
            class="absolute bottom-0 flex h-6 items-center justify-center border-l border-border-low tabular-nums"
            :style="placeSpan(span)"
          >
            <span
              class="min-w-5 rounded-full px-1 text-center leading-5"
              :class="{ 'bg-primary font-medium text-primary-foreground': isPresent }"
              >{{ name }}</span
            >
          </time>
        </div>
      </div>
      <div class="relative" :style="{ height: `${sizes.rowsHeight}px` }">
        <div
          aria-hidden="true"
          class="absolute inset-y-0"
          :style="{ left: `${sizes.nameWidth}px`, width: `${sizes.daysWidth}px` }"
        >
          <span
            v-for="{ span } in columns"
            :key="span.first"
            class="absolute inset-y-0 border-l border-border-low"
            :style="placeSpan(span)"
          />
          <span
            v-if="previewPlace"
            class="absolute inset-y-0 bg-theme-subtle"
            :style="previewPlace"
          />
          <span v-if="todayPlace" class="absolute inset-y-0" :style="todayPlace">
            <span data-today class="absolute inset-y-0 left-1/2 border-l-2 border-theme" />
          </span>
          <svg
            class="pointer-events-none absolute inset-0 z-10 size-full overflow-visible"
            fill="none"
          >
            <defs>
              <marker
                v-for="[kind, color] in [
                  ['plain', 'var(--muted-foreground)'],
                  ['contradicted', 'var(--warning-text)'],
                ]"
                :id="`${id}-${kind}`"
                :key="kind"
                viewBox="0 0 6 6"
                refX="6"
                refY="3"
                markerWidth="6"
                markerHeight="6"
                markerUnits="userSpaceOnUse"
                orient="auto"
              >
                <path d="M 0 0 L 6 3 L 0 6 z" :fill="color" />
              </marker>
            </defs>
            <path
              v-for="{ key, path, isContradicted } in shownLinks"
              :key="key"
              :data-link="isContradicted ? 'contradicted' : 'plain'"
              :d="path"
              :stroke="isContradicted ? 'var(--warning-text)' : 'var(--muted-foreground)'"
              :stroke-width="isContradicted ? 2 : 1.25"
              :stroke-dasharray="isContradicted ? '5 3' : undefined"
              stroke-linejoin="round"
              :marker-end="`url(#${id}-${isContradicted ? 'contradicted' : 'plain'})`"
            />
          </svg>
        </div>
        <div role="list" :aria-label="label">
          <div
            v-for="{ row, index, top, height, bars } in shownBars"
            :key="row.key"
            role="listitem"
            :aria-posinset="index + 1"
            :aria-setsize="rows.length"
            class="absolute left-0 flex border-b border-border-low"
            :class="{ 'flex-col': sizes.isStacked }"
            :style="{
              top: `${top}px`,
              height: `${height}px`,
              width: `${sizes.nameWidth + sizes.daysWidth}px`,
            }"
          >
            <div
              class="sticky left-0 z-20 shrink-0 bg-background"
              :class="{ 'h-full border-r': !sizes.isStacked }"
              :style="{
                width: `${sizes.isStacked ? sizes.visibleWidth : sizes.nameWidth}px`,
                height:
                  sizes.isStacked && row.kind === 'bars' ? `${sizes.nameHeight}px` : undefined,
              }"
            >
              <slot name="name" :row="row" :is-stacked="sizes.isStacked" />
            </div>
            <ul
              v-if="row.hasColumnTexts"
              class="absolute"
              :style="{
                left: `${sizes.nameWidth}px`,
                top: `${sizes.nameHeight + ROW_PADDING}px`,
                width: `${sizes.daysWidth}px`,
                height: `${COLUMN_TEXTS_HEIGHT}px`,
              }"
            >
              <li
                v-for="{ span } in columns"
                :key="span.first"
                class="absolute inset-y-0"
                :style="placeSpan(span)"
              >
                <slot name="column" :row="row" :span="span" />
              </li>
            </ul>
            <div
              class="absolute top-0 z-10"
              :style="{ left: `${sizes.nameWidth}px`, width: `${sizes.daysWidth}px` }"
            >
              <TimeChartBar
                v-for="{ bar, place } in bars"
                :key="bar.placeKey"
                :item="bar.item"
                :place-key="bar.placeKey"
                :place="place"
                :row-top="top"
                :is-movable="canMove(bar.item)"
                :can-edit="(field) => canEditDate(bar.item, field)"
                :is-refused="isRefused(bar.item.id)"
                :described-by="describeBar?.(bar.placeKey)"
                :class="{ 'opacity-60': isPreviewDragged && bar.item.id === preview?.itemId }"
                @focusin="select(bar.placeKey)"
                @grab="(event, end) => emit('grab', event, bar, end)"
              />
            </div>
          </div>
        </div>
      </div>
      <p
        v-if="rows.length === 0 && !isLoading"
        role="status"
        class="sticky left-0 p-4 text-sm text-muted-foreground"
        :style="{ width: `${sizes.visibleWidth}px` }"
      >
        {{ messages.empty }}
      </p>
    </div>
  </div>
</template>
