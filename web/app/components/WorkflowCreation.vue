<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import type { StatusDraft } from "~/components/WorkflowStatusDrafts.vue";
import { workflowMessages } from "~/messages/workflows";

/** Creates a workflow, with its first statuses if the user wants, and opens it. */
const props = defineProps<{
  workspace: { id: string; slug: string };
  categories: readonly StatusCategory[];
}>();

const messages = useMessages(workflowMessages);
const { createWorkflow } = useWorkflowRequests(props.workspace.id);
const { describeStatusFields } = useStatusFieldTexts();
const openFromHere = useNavigationFromHere();

const EMPTY: WorkflowDetails = { name: "", description: "" };
const details = shallowRef(EMPTY);
const drafts = shallowRef<StatusDraft[]>([]);
/** As they were in the last request, because the API names a refused one by its place there. */
const sentDrafts = shallowRef<StatusDraft[]>([]);

const isCreated = ref(false);
reportUnsavedEdits(
  computed(
    () => !isCreated.value && (!isSameContent(EMPTY, details.value) || drafts.value.length > 0),
  ),
);

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  sentDrafts.value = drafts.value;
  const statuses = drafts.value.map(({ content }) => content);
  const { id } = await createWorkflow(details.value, statuses);
  // Nothing in the form is worth a question any more, which the page has to know before it is left.
  isCreated.value = true;
  await nextTick();
  await openFromHere(`/${props.workspace.slug}/workflows/${id}`);
});
const { name: nameError, description: descriptionError, problem } = useWorkflowErrors(error);

const draftErrors = computed(() => {
  const rejected = rejectedFields(error.value);
  return new Map(
    sentDrafts.value.map(({ id }, index) => {
      const prefix = `statuses.${index}.`;
      const fields = rejected
        .filter((field) => field.startsWith(prefix))
        .map((field) => field.slice(prefix.length));
      return [id, describeStatusFields(fields)];
    }),
  );
});
</script>

<template>
  <!-- The API validates the fields, so the browser's own messages are turned off. -->
  <form class="max-w-lg space-y-5" novalidate @submit.prevent="submit">
    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>
    <WorkflowFields
      v-model="details"
      :name-error="nameError"
      :description-error="descriptionError"
    />
    <StatusCategoriesMissing v-if="categories.length === 0" :workspace-slug="workspace.slug" />
    <WorkflowStatusDrafts v-else v-model="drafts" :categories="categories" :errors="draftErrors" />
    <Button
      type="submit"
      class="touch-target aria-disabled:opacity-50"
      :aria-disabled="isSubmitting"
    >
      {{ isSubmitting ? messages.create.submitting : messages.create.submit }}
    </Button>
  </form>
</template>
