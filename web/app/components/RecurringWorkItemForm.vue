<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { buttonVariants } from "~/components/ui/button";
import type { components } from "~/generated/api";
import { recurringWorkItemMessages } from "~/messages/recurringWorkItems";

/**
 * Changes a schedule and opens its page. The API refuses an edit that started before somebody else's
 * change. The form then shows the current schedule with the edit on top.
 */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  tree: WorkspaceTree;
  schedule: RecurringWorkItem;
  show: (current: RecurringWorkItem) => Promise<void>;
}>();

const messages = useMessages(recurringWorkItemMessages);
const requests = useRecurringWorkItemRequests(props.workspace.id);
const openFromHere = useNavigationFromHere();
const schedulePath = computed(() =>
  toRecurringWorkItemPath(props.workspace.slug, props.schedule.id),
);

const { content, isEdited, contested, isContested, save } = useRebasedEdit(
  () => readRecurringWorkItemContent(props.schedule),
  rebaseRecurringWorkItem,
);
reportUnsavedEdits(isEdited);

/** Ends once the property has the state after that, also after a refusal. */
async function send(edits: Partial<RecurringWorkItemContent>): Promise<void> {
  const { schedule, show } = props;
  try {
    await show(await requests.change(schedule, toRecurringWorkItemChange(edits)));
  } catch (failure) {
    if (isRefusal(failure, "RECURRING_WORK_ITEM_CHANGED")) {
      await show(await requests.load(schedule.id));
    }
    throw failure;
  } finally {
    await nextTick();
  }
}

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  if (!isEdited.value) return;
  await save(send);
  await nextTick();
  // The user may have gone on while the request was on its way.
  if (!isEdited.value) await openFromHere(schedulePath.value);
});
const { problem } = useRecurringWorkItemErrors(error);
/** Somebody else's change can also come without a refusal, when the user returns to the tab. */
const notice = computed(
  () => problem.value ?? (isContested.value ? messages.value.refused.changedMeanwhile : undefined),
);
</script>

<template>
  <!-- The API validates the fields, so the browser's own messages are turned off. -->
  <form class="max-w-xl space-y-5" novalidate @submit.prevent="submit">
    <RecurringWorkItemFields
      :workspace="workspace"
      :tree="tree"
      :content="content"
      :error="error"
      :schedule="schedule"
      :stored="contested"
      @change="content = { ...content, ...$event }"
    />
    <Alert v-if="notice" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ notice }}</AlertDescription>
    </Alert>
    <div class="flex flex-wrap gap-2">
      <Button
        type="submit"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting || !isEdited"
      >
        {{ isSubmitting ? messages.edit.submitting : messages.edit.submit }}
      </Button>
      <NuxtLink
        :to="schedulePath"
        :class="buttonVariants({ variant: 'outline', class: 'touch-target' })"
      >
        {{ messages.edit.cancel }}
      </NuxtLink>
    </div>
  </form>
</template>
