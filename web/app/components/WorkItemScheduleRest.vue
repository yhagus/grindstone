<script setup lang="ts">
import { workItemScheduleMessages } from "~/messages/workItemSchedule";

/** Says that a layout over time does not show every work item of its days, and offers the next ones. */
defineProps<{ schedule: WorkItemSchedule }>();

const messages = useMessages(workItemScheduleMessages);
</script>

<template>
  <LoadFailure
    v-if="schedule.datedFailure.value"
    :error="schedule.datedFailure.value"
    @retry="schedule.loadMoreDated"
  />
  <div
    v-else-if="schedule.hasMoreDated.value && !schedule.isLoading.value"
    class="flex flex-wrap items-center gap-2 text-sm"
  >
    <p role="status">
      {{ messages.incomplete(schedule.dated.value?.length ?? 0, schedule.datedCount.value) }}
    </p>
    <Button type="button" variant="outline" class="touch-target" @click="schedule.loadMoreDated">
      {{ messages.more }}
    </Button>
  </div>
</template>
