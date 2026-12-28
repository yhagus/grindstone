<script setup lang="ts">
import { CircleCheck, UserCheck } from "@lucide/vue";

import { commentMessages } from "~/messages/comments";

/** Who has to follow the comment up, and the work items that came from it. */
const props = defineProps<{ comment: WorkItemComment; isLocked: boolean }>();
const emit = defineEmits<{ complete: [isDone: boolean] }>();

const messages = useMessages(commentMessages);
const { formatDateTime } = useDates();
const { workspaceSlug } = useDiscussionContext();
const toItemLink = useWorkItemLink(workspaceSlug);

const isDone = computed(() => props.comment.assignment?.completedAt !== undefined);
const state = computed(() => {
  const { assignment } = props.comment;
  if (!assignment) return "";
  const { assignedTo, doneBy } = messages.value.followUp;
  const { assignee, completedAt } = assignment;
  return completedAt
    ? doneBy(assignee.name, formatDateTime(completedAt))
    : assignedTo(assignee.name);
});

function handleClick(): void {
  if (!props.isLocked) emit("complete", !isDone.value);
}
</script>

<template>
  <div v-if="comment.assignment" class="flex flex-wrap items-center gap-x-3 gap-y-1">
    <p
      class="flex min-w-0 items-center gap-1 text-xs font-medium"
      :class="{ 'text-success': isDone }"
    >
      <component
        :is="isDone ? CircleCheck : UserCheck"
        aria-hidden="true"
        class="size-4 shrink-0"
      />
      <span class="wrap-anywhere">{{ state }}</span>
    </p>
    <Button
      v-if="comment.canComplete"
      type="button"
      variant="outline"
      size="sm"
      class="touch-target aria-disabled:opacity-50"
      :aria-disabled="isLocked"
      @click="handleClick"
    >
      {{ isDone ? messages.followUp.reopen : messages.followUp.complete }}
    </Button>
  </div>
  <div v-if="comment.convertedItems.length > 0" class="text-xs">
    <p class="text-muted-foreground">{{ messages.followUp.converted }}</p>
    <ul>
      <li v-for="item in comment.convertedItems" :key="item.id">
        <NuxtLink
          :to="toItemLink(item.key)"
          class="inline-flex touch-target items-center rounded-sm font-medium wrap-anywhere underline underline-offset-4"
        >
          {{ item.key }}: {{ item.title }}
        </NuxtLink>
      </li>
    </ul>
  </div>
</template>
