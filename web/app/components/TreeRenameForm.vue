<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { treeMessages } from "~/messages/tree";

const props = defineProps<{ workspaceId: string; node: ReachedNode }>();
const emit = defineEmits<{ renamed: [name: string] }>();

const messages = useMessages(treeMessages);
const { renameNode } = useTreeRequests(props.workspaceId);

const name = ref(props.node.name);
/** The state that the edit started from. The tree can load a newer one meanwhile. */
const revision = ref(props.node.updatedAt);

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  try {
    const renamed = await renameNode(props.node, revision.value, name.value);
    emit("renamed", renamed.name);
  } catch (failure) {
    if (isRefusal(failure, "TREE_CHANGED")) {
      // The form now shows the current name, so the user can decide to replace that one.
      await nextTick();
      revision.value = props.node.updatedAt;
    }
    throw failure;
  }
});
const { name: nameError, problem } = useTreeErrors(error, () =>
  messages.value.rename.changedMeanwhile(props.node.name),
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
