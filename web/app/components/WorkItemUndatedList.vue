<script setup lang="ts">
import { workItemScheduleMessages } from "~/messages/workItemSchedule";

/** The work items without dates beside a layout over time, page by page, from where the user schedules them. */
const props = defineProps<{
  schedule: WorkItemSchedule;
  properties: readonly string[];
  canReschedule: (item: WorkItem) => boolean;
  canMove: (item: WorkItem) => boolean;
  isRefused: (itemId: string) => boolean;
  draggedId?: string;
  /** Whether dropping what the user drags here takes away its dates. */
  isDropTarget: boolean;
}>();
const emit = defineEmits<{
  grab: [event: PointerEvent, item: WorkItem];
  edit: [item: WorkItem, anchor: HTMLElement];
  /** The last ones came, and this is the first of them. The focus needs a place. */
  added: [item: WorkItem];
}>();
defineSlots<{ item?(props: { item: WorkItem }): unknown }>();

const messages = useMessages(workItemScheduleMessages);
const rest = useTemplateRef("rest");
const showMore = useShowMore(rest, {
  load: () => props.schedule.loadMoreUndated(),
  readItems: () => props.schedule.undated.value ?? [],
  focusItem: (item) => emit("added", item),
});
</script>

<template>
  <WorkItemScheduleList
    :title="messages.undated.title"
    :count="schedule.undatedCount.value"
    :items="schedule.undated.value ?? []"
    :properties="properties"
    :can-reschedule="canReschedule"
    :can-move="canMove"
    :is-refused="isRefused"
    :dragged-id="draggedId"
    :class="{ 'ring-2 ring-theme': isDropTarget }"
    @grab="(event, item) => emit('grab', event, item)"
    @edit="(item, anchor) => emit('edit', item, anchor)"
  >
    <template #item="{ item }"><slot name="item" :item="item" /></template>
    <div ref="rest">
      <LoadFailure
        v-if="schedule.undatedFailure.value"
        :error="schedule.undatedFailure.value"
        class="mt-2"
        @retry="showMore"
      />
      <Button
        v-else-if="schedule.hasMoreUndated.value"
        type="button"
        variant="ghost"
        size="sm"
        class="mt-1 touch-target"
        @click="showMore"
      >
        {{ messages.more }}
      </Button>
    </div>
    <p v-if="schedule.undated.value?.length === 0" class="p-1 text-sm text-muted-foreground">
      {{ messages.undated.empty }}
    </p>
    <p v-else-if="schedule.undated.value?.some(canMove)" class="p-1 text-xs text-muted-foreground">
      {{ messages.undated.hint }}
    </p>
  </WorkItemScheduleList>
</template>
