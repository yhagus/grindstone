<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { timeChartMessages } from "~/messages/timeChart";
import type { BarPlace } from "~/utils/timeChart";
import type { CanEditDate, DateField } from "~/utils/workItemSchedule";

/**
 * A work item over its days in a chart, or a sign for its only date. Its link opens it over the page. Each end
 * has a handle for whoever may change the date there.
 */
const props = defineProps<{
  item: WorkItem;
  placeKey: string;
  place: BarPlace;
  /** Where the row begins, because the bar stands in that. */
  rowTop: number;
  isMovable: boolean;
  canEdit: CanEditDate;
  isRefused: boolean;
  /** What else describes the work item, by the ID of its element. */
  describedBy?: string;
}>();
const emit = defineEmits<{
  /** The press on the bar, or on the handle of a date. */
  grab: [event: PointerEvent, end?: DateField];
}>();

/** The least width at which the title can be read. */
const TITLE_WIDTH = 72;

const route = useRoute();
const messages = useMessages(timeChartMessages);
const describeDates = useItemDateTexts();
const { isSelected, describeProperty } = useWorkItemContext();

const width = computed(() => Math.max(props.place.right - props.place.left, 4));
const isCurrent = computed(() => isSelected(props.placeKey));
const datesText = computed(() => describeDates(props.item) ?? "");
const borderColor = computed(() => {
  if (props.isRefused) return "var(--destructive)";
  if (isCurrent.value) return "var(--primary)";
  return `color-mix(in srgb, ${props.item.status.color} 55%, var(--card))`;
});
const description = computed(
  () =>
    [props.isRefused ? toRefusalId(props.item.id) : undefined, props.describedBy]
      .filter(Boolean)
      .join(" ") || undefined,
);
/** Of a single date, only the handle that adds the other one. Moving the sign changes the date itself. */
const handles = computed(() => {
  const { startDate, dueDate } = props.item;
  const { isMark, isContinued, goesOn } = props.place;
  const ends: { field: DateField; isThere: boolean }[] = [
    { field: "startDate", isThere: isMark ? !startDate : !isContinued },
    { field: "dueDate", isThere: isMark ? !dueDate : !goesOn },
  ];
  return ends.filter(({ field, isThere }) => isThere && props.canEdit(field));
});
</script>

<template>
  <div
    :data-place="placeKey"
    data-bar
    class="group absolute text-xs select-none [-webkit-touch-callout:none]"
    :class="{ 'cursor-grab': isMovable }"
    :style="{
      left: `${place.left}px`,
      width: `${width}px`,
      top: `${place.top - rowTop}px`,
      height: `${place.height}px`,
    }"
    @dragstart.prevent
    @pointerdown="isMovable && emit('grab', $event)"
  >
    <NuxtLink
      :data-item-id="item.id"
      :to="toOpenWorkItem(route.query, item.key)"
      :replace="Boolean(route.query.item)"
      :aria-current="isCurrent || undefined"
      :aria-label="messages.bar(item.title, datesText)"
      :aria-describedby="description"
      aria-keyshortcuts="F2 Shift+ArrowLeft Shift+ArrowRight Alt+Shift+ArrowLeft Alt+Shift+ArrowRight Control+Shift+ArrowLeft Control+Shift+ArrowRight"
      :title="
        [nameWorkItem(item), datesText, describeProperty(item, 'status')]
          .filter(Boolean)
          .join(' · ')
      "
      class="flex size-full min-w-0 items-center text-foreground outline-offset-2 focus-visible:outline-2 focus-visible:outline-ring"
      :class="place.isMark ? 'justify-center' : 'gap-1 rounded-sm border px-1.5 font-medium'"
      :style="
        place.isMark
          ? undefined
          : {
              backgroundColor: `color-mix(in srgb, ${item.status.color} 16%, var(--card))`,
              borderColor,
              borderLeftWidth: place.isContinued ? '0' : undefined,
              borderRightWidth: place.goesOn ? '0' : undefined,
            }
      "
    >
      <span
        v-if="place.isMark"
        class="size-3 rotate-45 rounded-[2px] border-2"
        :class="{ 'ring-2 ring-primary': isCurrent, 'border-destructive!': isRefused }"
        :style="{
          borderColor: item.status.color,
          backgroundColor: item.dueDate ? item.status.color : 'var(--card)',
        }"
      />
      <template v-else>
        <CircleAlert
          v-if="isRefused"
          class="size-3.5 shrink-0 text-destructive"
          aria-hidden="true"
        />
        <!-- It stays in sight while the start of the bar is behind the names of the rows. -->
        <span
          v-if="width >= TITLE_WIDTH"
          class="sticky left-[calc(var(--name-width)+0.375rem)] max-w-full truncate"
          >{{ item.title }}</span
        >
      </template>
    </NuxtLink>
    <span
      v-for="{ field } in handles"
      :key="field"
      :data-end="field"
      aria-hidden="true"
      class="absolute inset-y-0 z-10 flex w-2.5 cursor-ew-resize items-center justify-center pointer-coarse:w-7"
      :class="
        field === 'startDate'
          ? 'right-full -mr-1 pointer-coarse:-mr-1.5'
          : 'left-full -ml-1 pointer-coarse:-ml-1.5'
      "
      @pointerdown.stop="emit('grab', $event, field)"
    >
      <span
        class="h-3.5 w-1 rounded-full bg-muted-foreground opacity-0 group-focus-within:opacity-100 group-hover:opacity-100 pointer-coarse:opacity-100"
      />
    </span>
  </div>
</template>
