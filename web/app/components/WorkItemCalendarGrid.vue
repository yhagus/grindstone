<script setup lang="ts">
import { workItemCalendarMessages } from "~/messages/workItemCalendar";
import type { DaySpan } from "~/utils/civilDays";

/**
 * The days of a month or week as a grid, with the work items as bars over them. One day is a stop for Tab, and
 * the keys of the ARIA grid pattern move to the others. `hasBars` is false without the room to read titles: a day
 * then says only how many work items it has.
 */
const props = defineProps<{
  /** Names the period. */
  label: string;
  weeks: readonly (readonly string[])[];
  /** The days that the calendar is about. The others only complete a week. */
  period: DaySpan;
  scale: CalendarScale;
  today: string;
  activeDay: string;
  /** As `sortBySpan()` returns them. */
  scheduled: readonly { item: WorkItem; span: DaySpan }[];
  hasBars: boolean;
  isLoading: boolean;
  canMove: (item: WorkItem) => boolean;
  isRefused: (itemId: string) => boolean;
  /** The work item on its way with the pointer, and the days that it would get. */
  draggedId?: string;
  markedSpan?: DaySpan;
}>();
const emit = defineEmits<{
  /** The user went to a day. It can be out of sight. */
  go: [day: string];
  /** The user wants to see the work items of a day, from that one on if there is one. */
  open: [day: string, item?: WorkItem];
  grab: [event: PointerEvent, item: WorkItem];
}>();

/** The room for the number of the day, for one bar, and for how many more there are, in pixels. */
const HEAD_HEIGHT = 28;
const MOUSE_SIZES = { lane: 24, rest: 22 };
const TOUCH_SIZES = { lane: 48, rest: 46 };
const MOUSE_LANE_COUNTS: Record<CalendarScale, number> = { month: 3, week: 12 };
/** Fewer of the higher ones, so that a month does not get twice as long. */
const TOUCH_LANE_COUNTS: Record<CalendarScale, number> = { month: 2, week: 8 };

const id = useId();
const messages = useMessages(workItemCalendarMessages);
const { formatWeekday, formatWeekdayDate } = useDates();
const { select } = useWorkItemContext();

const hasLargeTargets = useHasLargeTargets();
const sizes = computed(() => (hasLargeTargets.value ? TOUCH_SIZES : MOUSE_SIZES));
const laneCount = computed(
  () => (hasLargeTargets.value ? TOUCH_LANE_COUNTS : MOUSE_LANE_COUNTS)[props.scale],
);
const rowHeight = computed(() =>
  props.hasBars ? HEAD_HEIGHT + laneCount.value * sizes.value.lane + sizes.value.rest : 48,
);

const rows = computed(() =>
  props.weeks.map((days) => {
    const bars = layOutWeek(days, props.scheduled);
    return {
      key: days[0],
      days: days.map((day, column) => {
        const here = bars.filter((bar) => bar.column <= column && column < bar.column + bar.length);
        return {
          day,
          count: here.length,
          bars: bars.filter((bar) => bar.column === column && bar.lane < laneCount.value),
          hidden: here.filter(({ lane }) => lane >= laneCount.value).map(({ item }) => item),
        };
      }),
    };
  }),
);
const headings = computed(() => props.weeks[0] ?? []);

/** Where a key leads from `day`. */
function findDay(day: string, key: string): string | undefined {
  const week = props.weeks.find((days) => days.includes(day));
  switch (key) {
    case "ArrowLeft":
      return addDays(day, -1);
    case "ArrowRight":
      return addDays(day, 1);
    case "ArrowUp":
      return addDays(day, -7);
    case "ArrowDown":
      return addDays(day, 7);
    case "Home":
      return week?.[0];
    case "End":
      return week?.at(-1);
    case "PageUp":
      return movePeriod(props.scale, day, -1);
    case "PageDown":
      return movePeriod(props.scale, day, 1);
    default:
      return undefined;
  }
}

function handleKey(event: KeyboardEvent, day: string): void {
  if (event.altKey || event.metaKey || event.ctrlKey || event.shiftKey) return;
  // On a work item in the day, Enter opens that.
  if (event.key === "Enter" && event.target === event.currentTarget) {
    event.preventDefault();
    return emit("open", day);
  }
  const target = findDay(props.activeDay, event.key);
  if (!target) return;
  event.preventDefault();
  emit("go", target);
}

function handleFocus({ target, currentTarget }: FocusEvent, day: string): void {
  if (target === currentTarget && day !== props.activeDay) emit("go", day);
}
</script>

<template>
  <div class="min-w-0">
    <p :id="`${id}-keys`" class="sr-only">{{ messages.keys }}</p>
    <div
      role="grid"
      :aria-label="label"
      :aria-describedby="`${id}-keys`"
      :aria-busy="isLoading"
      class="isolate rounded-lg border bg-background text-xs"
    >
      <div role="row" class="grid grid-cols-7 border-b">
        <div
          v-for="day in headings"
          :key="day"
          role="columnheader"
          :aria-label="formatWeekday(day, 'long')"
          class="truncate px-2 py-1.5 font-medium text-muted-foreground max-md:px-0 max-md:text-center"
        >
          {{ formatWeekday(day, "short") }}
        </div>
      </div>
      <div
        v-for="row in rows"
        :key="row.key"
        role="row"
        class="grid grid-cols-7 border-b last:border-b-0"
      >
        <div
          v-for="{ day, count, bars, hidden } in row.days"
          :key="day"
          role="gridcell"
          :data-day="day"
          :tabindex="day === activeDay ? 0 : -1"
          :aria-label="messages.day(formatWeekdayDate(day), count)"
          :aria-selected="day === activeDay"
          :aria-current="day === today ? 'date' : undefined"
          class="relative cursor-default border-r border-border-low outline-offset-[-2px] last:border-r-0"
          :class="{
            'bg-sidebar': !isInSpan(day, period),
            'bg-secondary': day === activeDay,
            'bg-theme-subtle!': markedSpan && isInSpan(day, markedSpan),
          }"
          :style="{ height: `${rowHeight}px` }"
          @focus="handleFocus($event, day)"
          @keydown="handleKey($event, day)"
        >
          <span
            aria-hidden="true"
            class="absolute top-1 left-1 grid h-5 min-w-5 place-items-center rounded-full px-1 tabular-nums max-md:left-1/2 max-md:-translate-x-1/2"
            :class="{
              'bg-primary font-medium text-primary-foreground': day === today,
              'text-muted-foreground': day !== today && !isInSpan(day, period),
            }"
          >
            {{ Number(day.slice(-2)) }}
          </span>
          <template v-if="hasBars">
            <WorkItemCalendarBar
              v-for="bar in bars"
              :key="bar.item.id"
              :bar="bar"
              :is-movable="canMove(bar.item)"
              :is-refused="isRefused(bar.item.id)"
              class="absolute z-10"
              :class="{ 'opacity-50': draggedId === bar.item.id }"
              :style="{
                top: `${HEAD_HEIGHT + bar.lane * sizes.lane}px`,
                left: bar.isContinued ? '0' : '3px',
                width: `calc(${bar.length * 100}% - ${(bar.isContinued ? 0 : 3) + (bar.goesOn ? 0 : 4)}px)`,
              }"
              @focusin="select(toScheduledPlaceKey(bar.item.id))"
              @pointerdown="canMove(bar.item) && emit('grab', $event, bar.item)"
            />
            <button
              v-if="hidden.length > 0"
              type="button"
              tabindex="-1"
              :aria-label="messages.moreOn(hidden.length, formatWeekdayDate(day))"
              class="absolute inset-x-1 bottom-0.5 h-5 truncate rounded-sm px-1 text-left font-medium text-muted-foreground hover:bg-accent hover:text-foreground pointer-coarse:h-11"
              @click="emit('open', day, hidden[0])"
            >
              {{ messages.more(hidden.length) }}
            </button>
          </template>
          <span
            v-else-if="count > 0"
            aria-hidden="true"
            class="absolute bottom-1 left-1/2 -translate-x-1/2 text-xs font-medium text-muted-foreground tabular-nums"
          >
            {{ count }}
          </span>
        </div>
      </div>
    </div>
  </div>
</template>
