<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { treeMessages } from "~/messages/tree";

/** Confirms that `project` is archived, or that this ends. */
const props = defineProps<{
  workspaceId: string;
  project: ReachedEntry;
  task: "archive" | "unarchive";
}>();
const emit = defineEmits<{ changed: [] }>();

const messages = useMessages(treeMessages);
const { setArchived } = useTreeRequests(props.workspaceId);

const texts = computed(() => messages.value[props.task]);
/** The state that the user decided about. The tree can load a newer one meanwhile. */
const revision = ref(props.project.updatedAt);

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  try {
    await setArchived(props.project, revision.value, props.task === "archive");
    emit("changed");
  } catch (failure) {
    if (isTreeConflict(failure)) {
      await nextTick();
      revision.value = props.project.updatedAt;
    }
    throw failure;
  }
});
const { problem } = useTreeErrors(error, () => texts.value.changedMeanwhile);
</script>

<template>
  <form class="space-y-5" @submit.prevent="submit">
    <p class="text-sm">{{ texts.effect }}</p>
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
