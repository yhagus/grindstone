<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import type { components } from "~/generated/api";
import { recurringWorkItemMessages } from "~/messages/recurringWorkItems";

/** Adds a schedule and opens it. `listId` is the list to offer first, or empty. */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  tree: WorkspaceTree;
  listId: string;
}>();

const messages = useMessages(recurringWorkItemMessages);
const { preferences } = usePreferences();
const { create } = useRecurringWorkItemRequests(props.workspace.id);
const openFromHere = useNavigationFromHere();

const { content, isEdited, discard } = useRebasedEdit(() => {
  const timeZone = preferences.value.timeZone || readDeviceTimeZone();
  return startRecurringWorkItem(props.listId, readToday(new Date(), timeZone), timeZone);
}, rebaseRecurringWorkItem);
reportUnsavedEdits(isEdited);

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  const sent = content.value;
  const created = await create(toNewRecurringWorkItem(sent));
  // The user may have typed on while the request was on its way.
  if (content.value === sent) discard();
  await nextTick();
  await openFromHere(toRecurringWorkItemPath(props.workspace.slug, created.id));
});
const { problem } = useRecurringWorkItemErrors(error);
</script>

<template>
  <!-- The API validates the fields, so the browser's own messages are turned off. -->
  <form class="max-w-xl space-y-5" novalidate @submit.prevent="submit">
    <RecurringWorkItemFields
      :workspace="workspace"
      :tree="tree"
      :content="content"
      :error="error"
      @change="content = { ...content, ...$event }"
    />
    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>
    <Button
      type="submit"
      class="touch-target aria-disabled:opacity-50"
      :aria-disabled="isSubmitting"
    >
      {{ isSubmitting ? messages.create.submitting : messages.create.submit }}
    </Button>
  </form>
</template>
