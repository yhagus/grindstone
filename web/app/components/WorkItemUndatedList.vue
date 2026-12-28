<script setup lang="ts">
import { workItemScheduleMessages } from "~/messages/workItemSchedule";

/** The work items without dates beside a layout over time, page by page, from where the user schedules them. */
defineProps<{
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
}>();
defineSlots<{ item?(props: { item: WorkItem }): unknown }>();

const messages = useMessages(workItemScheduleMessages);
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
    <LoadFailure
      v-if="schedule.undatedFailure.value"
      :error="schedule.undatedFailure.value"
      class="mt-2"
      @retry="schedule.loadMoreUndated"
    />
    <Button
      v-else-if="schedule.hasMoreUndated.value"
      type="button"
      variant="ghost"
      size="sm"
      class="mt-1 touch-target"
      @click="schedule.loadMoreUndated"
    >
      {{ messages.more }}
    </Button>
    <p v-if="schedule.undated.value?.length === 0" class="p-1 text-sm text-muted-foreground">
      {{ messages.undated.empty }}
    </p>
    <p v-else-if="schedule.undated.value?.some(canMove)" class="p-1 text-xs text-muted-foreground">
      {{ messages.undated.hint }}
    </p>
  </WorkItemScheduleList>
</template>
