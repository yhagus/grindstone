<script setup lang="ts">
import { publicationMessages } from "~/messages/publications";

/** Asks who can use `form` without an account. Open it with `showDialog("intake-form")` after setting `form`. */
defineProps<{
  workspaceId: string;
  project: PlanningProject;
  form: Pick<IntakeForm, "id" | "name"> | undefined;
  /** Whether the page has changes to the form that are not saved. */
  isEdited?: boolean;
}>();
const emit = defineEmits<{ closed: [] }>();

const messages = useMessages(publicationMessages);
const { useDialogModel, returnFocus } = useFrameDialogs();
const isOpen = useDialogModel("intake-form");

function handleCloseFocus(event: Event): void {
  returnFocus(event);
  emit("closed");
}

onBeforeUnmount(() => {
  isOpen.value = false;
});
</script>

<template>
  <Dialog v-model:open="isOpen">
    <DialogContent v-if="form" class="max-w-2xl" @close-auto-focus="handleCloseFocus">
      <div class="space-y-2 pr-8">
        <DialogTitle class="wrap-anywhere">{{ messages.title(form.name) }}</DialogTitle>
        <DialogDescription>{{ messages.kinds.form.detail }}</DialogDescription>
      </div>
      <IntakeFormPublication
        :key="form.id"
        :workspace-id="workspaceId"
        :project="project"
        :form-id="form.id"
        :is-edited="isEdited"
      />
    </DialogContent>
  </Dialog>
</template>
