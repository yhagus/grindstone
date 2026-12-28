<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";
import type { CSSProperties } from "vue";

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

/** The least width at which the sign for the status fits, and at which the title can be read too. */
const ICON_WIDTH = 18;
const TITLE_WIDTH = 90;
/** How wide the handle of a date is, and how much of it lies over the bar. */
const MOUSE_HANDLE = { size: 10, overlap: 4 };
const TOUCH_HANDLE = { size: 44, overlap: 0 };

const route = useRoute();
const nameBar = useItemBarName();
const { isSelected } = useWorkItemContext();
const hasLargeTargets = useHasLargeTargets();

const width = computed(() => Math.max(props.place.right - props.place.left, 4));
const targetWidth = computed(() => props.place.target.right - props.place.target.left);
const hasTitle = computed(() => width.value >= TITLE_WIDTH);
/** A tooltip stands on what is visible. On the link, it would describe that with the same words again. */
const name = computed(() => nameBar(props.item));
const isCurrent = computed(() => isSelected(props.placeKey));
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
const handleSizes = computed(() => (hasLargeTargets.value ? TOUCH_HANDLE : MOUSE_HANDLE));

/** Beside the bar, or over its end where another bar is near. A short bar there has none, only the other ways. */
function placeHandle(field: DateField): { isOutside: boolean; style: CSSProperties } | undefined {
  const { size, overlap } = handleSizes.value;
  const isStart = field === "startDate";
  const room = isStart ? props.place.room.before : props.place.room.after;
  const isOutside = room >= size - overlap;
  // The rest of the bar has to stay large enough to be taken as a whole.
  if (!isOutside && targetWidth.value < 3 * size) return undefined;
  const offset = `${isOutside ? overlap - size : 0}px`;
  return { isOutside, style: { width: `${size}px`, [isStart ? "left" : "right"]: offset } };
}
/** Of a single date, only the handle that adds the other one. Moving the sign changes the date itself. */
const handles = computed(() => {
  const { startDate, dueDate } = props.item;
  const { isMark, isContinued, goesOn } = props.place;
  const ends: { field: DateField; isThere: boolean }[] = [
    { field: "startDate", isThere: isMark ? !startDate : !isContinued },
    { field: "dueDate", isThere: isMark ? !dueDate : !goesOn },
  ];
  return ends.flatMap(({ field, isThere }) => {
    const handle = isThere && props.canEdit(field) ? placeHandle(field) : undefined;
    return handle ? { field, ...handle } : [];
  });
});
/** For a finger, the visible part stands at the end of the bar, and not in the middle of the handle. */
function alignGrip(field: DateField, isOutside: boolean): string {
  if (!hasLargeTargets.value) return "justify-center";
  if (isOutside) return field === "startDate" ? "justify-end pr-1.5" : "justify-start pl-1.5";
  return field === "startDate" ? "justify-start pl-px" : "justify-end pr-px";
}
</script>

<template>
  <div
    :data-place="placeKey"
    data-bar
    class="group absolute text-xs select-none [-webkit-touch-callout:none]"
    :class="{ 'cursor-grab': isMovable }"
    :style="{
      left: `${place.target.left}px`,
      width: `${targetWidth}px`,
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
      :aria-label="name"
      :aria-describedby="description"
      aria-keyshortcuts="F2 Shift+ArrowLeft Shift+ArrowRight Alt+Shift+ArrowLeft Alt+Shift+ArrowRight Alt+Shift+ArrowUp Alt+Shift+ArrowDown"
      class="flex size-full min-w-0 items-center justify-center text-foreground outline-offset-2 focus-visible:outline-2 focus-visible:outline-ring"
    >
      <span v-if="place.isMark" :title="name" class="relative grid size-4 place-items-center">
        <span
          class="absolute inset-0 rotate-45 rounded-[2px] border-2"
          :class="{ 'ring-2 ring-primary': isCurrent, 'border-destructive!': isRefused }"
          :style="{
            borderColor: item.status.color,
            backgroundColor: item.dueDate ? item.status.color : 'var(--card)',
          }"
        />
        <StatusEffectIcon
          :effect="item.status.effect"
          class="relative size-3"
          :style="item.dueDate ? { color: findInk(item.status.color) } : undefined"
        />
      </span>
      <span
        v-else
        :title="name"
        class="flex h-full min-w-0 shrink-0 items-center rounded-sm border font-medium"
        :class="hasTitle ? 'px-1.5' : 'justify-center'"
        :style="{
          width: `${width}px`,
          backgroundColor: `color-mix(in srgb, ${item.status.color} 16%, var(--card))`,
          borderColor,
          borderLeftWidth: place.isContinued ? '0' : undefined,
          borderRightWidth: place.goesOn ? '0' : undefined,
        }"
      >
        <!-- It stays in sight while the start of the bar is behind the names of the rows. -->
        <span
          class="sticky left-[calc(var(--name-width)+0.375rem)] flex max-w-full min-w-0 items-center justify-center gap-1"
        >
          <CircleAlert
            v-if="isRefused"
            class="size-3.5 shrink-0 text-destructive"
            aria-hidden="true"
          />
          <StatusEffectIcon
            v-if="hasTitle || !isRefused"
            :effect="item.status.effect"
            class="size-3.5"
            :class="{ 'rounded-full bg-card': width < ICON_WIDTH }"
          />
          <span v-if="hasTitle" class="truncate">{{ item.title }}</span>
        </span>
      </span>
    </NuxtLink>
    <span
      v-for="{ field, isOutside, style } in handles"
      :key="field"
      :data-end="field"
      aria-hidden="true"
      class="absolute inset-y-0 z-10 flex cursor-ew-resize items-center"
      :class="alignGrip(field, isOutside)"
      :style="style"
      @pointerdown.stop="emit('grab', $event, field)"
    >
      <span
        class="h-3.5 w-1 rounded-full bg-muted-foreground opacity-0 group-focus-within:opacity-100 group-hover:opacity-100 pointer-coarse:opacity-100"
      />
    </span>
  </div>
</template>
