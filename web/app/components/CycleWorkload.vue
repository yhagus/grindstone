<script setup lang="ts">
import { cycleReportMessages } from "~/messages/cycleReports";

/** Compares how much work of a cycle each person has. */
const props = defineProps<{
  /** Absent when the user may not view the assignees, and when there is no work item. */
  workload: CycleWorkload | undefined;
  scaleName: string | undefined;
  hasItems: boolean;
  /** Whether this shows how it was at the closure. */
  isRecorded: boolean;
}>();

const messages = useMessages(cycleReportMessages);
const titleId = useId();

const shares = computed(() => {
  if (!props.workload) return [];
  const { people, unassigned } = props.workload;
  const named = people.map(({ person, progress }) => ({ ...person, progress }));
  if (unassigned.total === 0) return named;
  return [
    ...named,
    { id: "unassigned", name: messages.value.workload.unassigned, progress: unassigned },
  ];
});
const most = computed(() =>
  Math.max(0, ...shares.value.map(({ progress }) => countWantedItems(progress))),
);
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-4">
    <div class="space-y-1">
      <h2 :id="titleId" class="text-xl font-semibold">{{ messages.workload.title }}</h2>
      <p class="max-w-3xl text-sm text-muted-foreground">
        {{ isRecorded ? messages.workload.recordedDetail : messages.workload.detail }}
        {{ messages.workload.shared }}
        <template v-if="scaleName">{{ messages.workload.scale(scaleName) }}</template>
      </p>
    </div>
    <ul v-if="shares.length > 0" class="max-w-xl divide-y border-y text-sm">
      <li v-for="{ id, name, progress } in shares" :key="id" class="py-3">
        <WorkloadShare :name="name" :progress="progress" :most="most" />
      </li>
    </ul>
    <p v-else class="text-sm text-muted-foreground">
      {{ hasItems ? messages.workload.hidden : messages.workload.empty }}
    </p>
  </section>
</template>
