<script setup lang="ts">
import { workItemTaskMessages } from "~/messages/workItemTasks";

/** Says until when work items that go to the Trash now can come back. */
const props = defineProps<{ workspaceId: string }>();

const messages = useMessages(workItemTaskMessages);
const deadline = useTrashDeadline(props.workspaceId, () => messages.value.trash);
</script>

<template>
  <p class="text-sm">{{ deadline }}</p>
</template>
