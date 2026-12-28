<script setup lang="ts">
import { workItemTaskMessages } from "~/messages/workItemTasks";

/**
 * Says what came of the last task, and reads it out. After a deletion, it leads to the Trash. Keep it on the
 * page also without an `outcome`.
 */
const props = defineProps<{ workspaceId: string; workspaceSlug: string; outcome?: TaskOutcome }>();

const messages = useMessages(workItemTaskMessages);

const isInTrash = computed(() => props.outcome?.task === "trash" && props.outcome.done.length > 0);
const texts = computed(() => {
  if (!props.outcome) return [];
  const { task, done, gone } = props.outcome;
  const { doneOne, doneMany } = messages.value.tasks[task];
  const [first] = done;
  return [
    first && (done.length === 1 ? doneOne(nameWorkItem(first)) : doneMany(done.length)),
    gone.length > 0 && messages.value.goneBefore(gone.map(({ key }) => key).join(", ")),
  ].filter(Boolean);
});
</script>

<template>
  <div role="status" class="space-y-1 text-sm" :class="{ 'sr-only': texts.length === 0 }">
    <p v-for="text in texts" :key="String(text)" class="wrap-anywhere">{{ text }}</p>
    <template v-if="isInTrash">
      <WorkItemTrashDeadline :workspace-id="workspaceId" />
      <NuxtLink
        :to="`/${workspaceSlug}/trash`"
        class="inline-flex touch-target items-center rounded-sm font-medium underline underline-offset-4"
      >
        {{ messages.trash.open }}
      </NuxtLink>
    </template>
  </div>
</template>
