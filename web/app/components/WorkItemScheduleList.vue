<script setup lang="ts">
import { CalendarClock, CircleAlert } from "@lucide/vue";

import { workItemScheduleMessages } from "~/messages/workItemSchedule";

/**
 * Work items under a heading, in a layout that shows them over time: those of a day, or those without dates.
 * Each has a button for its dates, and can be dragged from here. The slot comes after them,
 * and `item` below what is known of each.
 */
defineProps<{
  title: string;
  count: number;
  items: readonly WorkItem[];
  properties: readonly string[];
  canReschedule: (item: WorkItem) => boolean;
  canMove: (item: WorkItem) => boolean;
  isRefused: (itemId: string) => boolean;
  /** The work item on its way with the pointer. */
  draggedId?: string;
}>();
const emit = defineEmits<{
  /** The press on a work item, which can become a drag. */
  grab: [event: PointerEvent, item: WorkItem];
  /** `anchor` is the button for the dates. */
  edit: [item: WorkItem, anchor: HTMLElement];
}>();
defineSlots<{ default?(): unknown; item?(props: { item: WorkItem }): unknown }>();

const id = useId();
const messages = useMessages(workItemScheduleMessages);
const { canChoose } = useWorkItemContext();
const describeDates = useItemDateTexts();

function handlePress(event: PointerEvent, item: WorkItem, isMovable: boolean): void {
  const isOnControl =
    event.target instanceof Element && event.target.closest("button, label, input") !== null;
  if (isMovable && !isOnControl) emit("grab", event, item);
}

function handleEdit({ currentTarget }: MouseEvent, item: WorkItem): void {
  if (currentTarget instanceof HTMLElement) emit("edit", item, currentTarget);
}
</script>

<template>
  <section
    :aria-labelledby="id"
    tabindex="-1"
    class="min-w-0 rounded-lg bg-sidebar p-2 outline-none"
  >
    <h4 :id="id" class="flex min-h-8 items-center gap-2 px-1 text-sm font-medium">
      <span class="min-w-0 wrap-anywhere">{{ title }}</span>
      <WorkItemGroupCount v-if="count > 0" :count="count" />
    </h4>
    <ul class="space-y-2 empty:hidden">
      <li
        v-for="item in items"
        :key="item.id"
        :data-place="toScheduledPlaceKey(item.id)"
        class="relative rounded-xl bg-card p-3 pr-10 shadow-rest select-none [-webkit-touch-callout:none] hover:shadow-raised has-aria-[current=true]:ring-1 has-aria-[current=true]:ring-primary max-md:pr-14 pointer-coarse:pr-14"
        :class="{
          'cursor-grab': canMove(item),
          'opacity-50': draggedId === item.id,
          'ring-1 ring-destructive': isRefused(item.id),
        }"
        @pointerdown="handlePress($event, item, canMove(item))"
        @dragstart.prevent
      >
        <WorkItemEntry
          :item="item"
          :place-key="toScheduledPlaceKey(item.id)"
          :properties="properties"
        />
        <p
          v-if="describeDates(item)"
          class="mt-1 text-xs text-muted-foreground"
          :class="{ 'pl-7 max-md:pl-14 pointer-coarse:pl-14': canChoose(item) }"
        >
          {{ describeDates(item) }}
        </p>
        <slot name="item" :item="item" />
        <CircleAlert
          v-if="isRefused(item.id)"
          class="absolute right-3 bottom-2 size-4 text-destructive"
          aria-hidden="true"
        />
        <Button
          v-if="canReschedule(item)"
          type="button"
          variant="ghost"
          size="icon-sm"
          class="absolute top-1.5 right-1.5 touch-target"
          aria-haspopup="dialog"
          aria-keyshortcuts="F2"
          :aria-label="messages.change(item.key)"
          :aria-describedby="isRefused(item.id) ? toRefusalId(item.id) : undefined"
          :title="messages.change(item.key)"
          @click="handleEdit($event, item)"
        >
          <CalendarClock aria-hidden="true" />
        </Button>
      </li>
    </ul>
    <slot />
  </section>
</template>
