<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { treeMessages } from "~/messages/tree";

/** Adds a folder or list to `container`, which is a project or folder. Pages have `<PageCreateForm>`. */
const props = defineProps<{
  workspaceId: string;
  kind: Exclude<NodeKind, "page">;
  container: ReachedEntry;
}>();
const emit = defineEmits<{ created: [node: { name: string }] }>();

const messages = useMessages(treeMessages);
const { createNode } = useTreeRequests(props.workspaceId);

const name = ref("");
const { isSubmitting, error, submit } = useFormSubmission(async () => {
  emit("created", await createNode(props.kind, props.container, name.value));
});
const {
  name: nameError,
  destination: containerError,
  problem: otherProblem,
} = useTreeErrors(error, () => messages.value.errors.containerGone);
const problem = computed(() =>
  containerError.value ? messages.value.errors.containerGone : otherProblem.value,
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
      {{ isSubmitting ? messages.create.submitting : messages.create.submit }}
    </Button>
  </form>
</template>
