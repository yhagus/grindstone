<script setup lang="ts">
import { formPublicationMessages } from "~/messages/formPublication";

/** Who can use an intake form without an account, and what the user can do about it. */
const props = defineProps<{
  workspaceId: string;
  project: PlanningProject;
  formId: string;
  /** Whether the page has changes to the form that are not saved. */
  isEdited: boolean;
}>();

const messages = useMessages(formPublicationMessages);
const { form, publication } = useIntakeForm(props.workspaceId, props.project.id, props.formId);

/** Why nobody or not this user can publish the form. */
const obstacles = computed(() => {
  if (!form.value) return [];
  const { projectArchived, archived, listGone, noPermission } = messages.value.obstacles;
  const reasons: string[] = [];
  if (props.project.archivedAt) reasons.push(projectArchived);
  else if (form.value.archivedAt) reasons.push(archived);
  else if (!form.value.isOpen) reasons.push(listGone);
  if (!form.value.publication.canPublish) reasons.push(noPermission);
  return reasons;
});

function nameQuestion({ label, config }: IntakeQuestion): string {
  return messages.value.question(label, config.options.map(({ name }) => name).join(", "));
}

const publishedParts = computed(() => {
  if (!form.value) return [];
  const { seen, seenWithoutQuestions, files, fieldChanges, unsaved } = messages.value;
  const asked = form.value.questions.filter(({ isAsked }) => isAsked);
  return [
    asked.length > 0 ? seen(asked.map(nameQuestion).join("; ")) : seenWithoutQuestions,
    files[form.value.attachments],
    ...(asked.some(({ fieldId }) => fieldId) ? [fieldChanges] : []),
    ...(props.isEdited ? [unsaved] : []),
  ];
});
</script>

<template>
  <PublicationPanel
    :publication="publication"
    kind="form"
    :obstacles="obstacles"
    :published-parts="publishedParts"
  />
</template>
