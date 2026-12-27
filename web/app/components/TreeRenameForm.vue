<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { treeMessages } from "~/messages/tree";

const props = defineProps<{ workspaceId: string; entry: ReachedEntry }>();
const emit = defineEmits<{ renamed: [name: string] }>();

const messages = useMessages(treeMessages);
const { name, isSubmitting, nameError, problem, submit } = useTreeRename(
  props.workspaceId,
  () => props.entry,
  { onRenamed: (renamed) => emit("renamed", renamed) },
);
</script>

<template>
  <!-- The API validates the name, so the browser's own messages are turned off. -->
  <form class="space-y-5" novalidate @submit.prevent="submit">
    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>
    <TextField
      v-model="name"
      :label="messages.name"
      name="name"
      autocomplete="off"
      :error="nameError"
    />
    <Button
      type="submit"
      class="touch-target aria-disabled:opacity-50"
      :aria-disabled="isSubmitting"
    >
      {{ isSubmitting ? messages.rename.submitting : messages.rename.submit }}
    </Button>
  </form>
</template>
