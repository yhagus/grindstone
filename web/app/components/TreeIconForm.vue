<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { treeMessages } from "~/messages/tree";

/** Changes the icon of a project, folder or list. */
const props = defineProps<{ workspaceId: string; entry: ReachedEntry }>();
const emit = defineEmits<{ changed: [] }>();

const messages = useMessages(treeMessages);
const { changeEntry } = useTreeRequests(props.workspaceId);

const icon = ref(props.entry.icon);

const { isSubmitting, error, submit } = useTreeSubmission(
  () => props.entry,
  async (updatedAt) => {
    if (icon.value !== props.entry.icon) {
      await changeEntry(props.entry, { updatedAt, icon: icon.value });
    }
    emit("changed");
  },
);
const { problem } = useTreeErrors(error, () => messages.value.icon.changedMeanwhile);
</script>

<template>
  <form class="space-y-5" novalidate @submit.prevent="submit">
    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>
    <TreeIconField v-model="icon" :kind="entry.kind" />
    <Button
      type="submit"
      class="touch-target aria-disabled:opacity-50"
      :aria-disabled="isSubmitting"
    >
      {{ isSubmitting ? messages.icon.submitting : messages.icon.submit }}
    </Button>
  </form>
</template>
