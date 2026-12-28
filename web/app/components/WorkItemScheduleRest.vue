<script setup lang="ts">
import { workItemScheduleMessages } from "~/messages/workItemSchedule";

/** Says that a layout over time does not show every work item of its days, and offers the next ones. */
const props = defineProps<{ schedule: WorkItemSchedule }>();
const emit = defineEmits<{
  /** The last ones came, and this is the first of them. The focus needs a place. */
  added: [item: WorkItem];
}>();

const messages = useMessages(workItemScheduleMessages);
const frame = useTemplateRef("frame");
const showMore = useShowMore(frame, {
  load: () => props.schedule.loadMoreDated(),
  readItems: () => props.schedule.dated.value ?? [],
  focusItem: (item) => emit("added", item),
});
</script>

<template>
  <div v-show="schedule.datedFailure.value || schedule.hasMoreDated.value" ref="frame">
    <LoadFailure
      v-if="schedule.datedFailure.value"
      :error="schedule.datedFailure.value"
      @retry="showMore"
    />
    <div
      v-else-if="schedule.hasMoreDated.value && !schedule.isLoading.value"
      class="flex flex-wrap items-center gap-2 text-sm"
    >
      <p role="status">
        {{ messages.incomplete(schedule.dated.value?.length ?? 0, schedule.datedCount.value) }}
      </p>
      <Button type="button" variant="outline" class="touch-target" @click="showMore">
        {{ messages.more }}
      </Button>
    </div>
  </div>
</template>
