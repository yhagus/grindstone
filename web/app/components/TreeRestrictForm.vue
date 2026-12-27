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
/** The state that the user decided about. The tree can load a newer one meanwhile. */
const revision = ref(props.folder.updatedAt);

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  try {
    await restrictFolder(props.folder, revision.value, props.task === "restrict");
    emit("changed");
  } catch (failure) {
    if (isTreeConflict(failure)) {
      await nextTick();
      revision.value = props.folder.updatedAt;
    }
    throw failure;
  }
});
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
