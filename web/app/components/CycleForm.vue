<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { cycleMessages } from "~/messages/cycles";

/**
 * Changes a cycle. The API refuses an edit that started before somebody else's change. The form then shows
 * the current cycle with the edit on top.
 */
const props = defineProps<{
  cycle: Cycle;
  members: readonly WorkspaceMember[];
  change: (updatedAt: string, edits: Partial<CycleContent>) => Promise<Cycle>;
  load: () => Promise<Cycle>;
  show: (current: Cycle) => Promise<void>;
}>();
const emit = defineEmits<{
  saved: [];
  /** The user is done with the form. */
  close: [];
}>();

const messages = useMessages(cycleMessages);
const { content, isEdited, contested, isContested, save } = useRebasedEdit(() =>
  readCycleContent(props.cycle),
);
reportUnsavedEdits(isEdited);
/** Nobody can change a closed cycle. The form then only keeps what the user typed. */
const isClosed = computed(() => props.cycle.state === "CLOSED");
watch(
  isClosed,
  () => {
    if (isClosed.value && !isEdited.value) emit("close");
  },
  { immediate: true },
);

/** Ends once the property has the state after that, also after a refusal. */
async function send(edits: Partial<CycleContent>): Promise<void> {
  try {
    await props.show(await props.change(props.cycle.updatedAt, edits));
  } catch (failure) {
    if (isRefusal(failure, "CYCLE_CHANGED")) await props.show(await props.load());
    throw failure;
  } finally {
    await nextTick();
  }
}

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  if (!isEdited.value || isClosed.value) return;
  await save(send);
  emit("saved");
  // The user may have gone on while the request was on its way.
  if (!isEdited.value) emit("close");
});
const { fields: errors, problem } = useCycleErrors(error);
</script>

<template>
  <!-- The API validates the fields, so the browser's own messages are turned off. -->
  <form class="space-y-5" novalidate @submit.prevent="submit">
    <CycleFields
      :content="content"
      :members="members"
      :errors="errors"
      :stored="contested"
      @change="content = { ...content, ...$event }"
    />
    <CycleRefusal v-if="problem && !isClosed" :error="error" />
    <Alert v-else-if="isClosed || isContested" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>
        {{ isClosed ? messages.page.closedEdit : messages.refused.changedMeanwhile }}
      </AlertDescription>
    </Alert>
    <div class="flex flex-wrap gap-2">
      <Button
        type="submit"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting || !isEdited || isClosed"
      >
        {{ isSubmitting ? messages.page.submitting : messages.page.submit }}
      </Button>
      <Button type="button" variant="outline" class="touch-target" @click="emit('close')">
        {{ messages.page.cancel }}
      </Button>
    </div>
  </form>
</template>
