<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { intakeMessages } from "~/messages/intake";

/** Adds an intake form to a project and opens it. */
const props = defineProps<{ workspace: { id: string; slug: string }; project: PlanningProject }>();

const messages = useMessages(intakeMessages);
const openFromHere = useNavigationFromHere();
const { create } = useIntakeForms(props.workspace.id, props.project.id);

const content = shallowRef(BLANK_INTAKE_FORM);
const isCreated = ref(false);
reportUnsavedEdits(
  computed(() => !isCreated.value && !isSameContent(BLANK_INTAKE_FORM, content.value)),
);

const { refused, note, explain } = useIntakeFormRefusals(() => content.value);
const { isSubmitting, error, submit } = useFormSubmission(async () => {
  const { id } = await note(() => create(content.value));
  // Nothing in the form is worth a question any more, which the page has to know before it is left.
  isCreated.value = true;
  await nextTick();
  await openFromHere(`${toIntakePath(props.workspace.slug, props.project)}/forms/${id}`);
});
const problem = computed(() => (error.value ? explain(error.value) : undefined));
</script>

<template>
  <!-- The API validates the fields, so the browser's own messages are turned off. -->
  <form class="space-y-8" novalidate @submit.prevent="submit">
    <IntakeFormFields
      v-model="content"
      :workspace-id="workspace.id"
      :project-id="project.id"
      :refused="refused"
    />
    <div class="max-w-3xl space-y-4">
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
    </div>
  </form>
</template>
