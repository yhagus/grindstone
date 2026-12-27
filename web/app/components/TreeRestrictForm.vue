<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { treeMessages } from "~/messages/tree";

/** Confirms that `folder` is restricted to those with a role in it, or that people inherit there again. */
const props = defineProps<{
  workspaceId: string;
  folder: ReachedNode;
  task: "restrict" | "unrestrict";
}>();
const emit = defineEmits<{ changed: [] }>();

const messages = useMessages(treeMessages);
const { restrictFolder } = useTreeRequests(props.workspaceId);

const texts = computed(() => messages.value[props.task]);

const { isSubmitting, error, submit } = useTreeSubmission(
  () => props.folder,
  async (updatedAt) => {
    await restrictFolder(props.folder, updatedAt, props.task === "restrict");
    emit("changed");
  },
);
const { problem: treeProblem } = useTreeErrors(error, () => texts.value.changedMeanwhile);
const problem = computed(() =>
  isRefusal(error.value, "DELEGATION_EXCEEDED") ? texts.value.exceeds : treeProblem.value,
);
</script>

<template>
  <form class="space-y-5" @submit.prevent="submit">
    <p class="text-sm">{{ texts.own }}</p>
    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>
    <Button
      type="submit"
      class="touch-target aria-disabled:opacity-50"
      :aria-disabled="isSubmitting"
    >
      {{ isSubmitting ? texts.submitting : texts.submit }}
    </Button>
  </form>
</template>
