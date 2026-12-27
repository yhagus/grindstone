<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { accessManagementMessages } from "~/messages/accessManagement";
import { statusCategoryMessages } from "~/messages/statusCategories";

/**
 * Changes a status category. The API refuses an edit that started before somebody else's change. The
 * form then shows the current category with the edit on top, like `<WorkflowStatusForm>`.
 */
const props = defineProps<{ workspaceId: string; category: StatusCategory }>();
const emit = defineEmits<{
  saved: [name: string];
  /** The category was deleted meanwhile. */
  gone: [];
  /** The user is done with the form. */
  close: [];
}>();

const messages = useMessages(statusCategoryMessages);
const common = useMessages(accessManagementMessages);
const { categories, reload, show } = useStatusCategories(props.workspaceId);
const { loadCategories, changeCategory } = useStatusCategoryRequests(props.workspaceId);

const { content, isEdited, contested, isContested, save } = useRebasedEdit<StatusCategoryContent>(
  () => {
    const { name, color, effect } = props.category;
    return { name, color, effect };
  },
);
reportUnsavedEdits(isEdited);

/** Sends the edits. Ends once the property of the form has the state after that, also after a refusal. */
async function change(edits: Partial<StatusCategoryContent>): Promise<void> {
  try {
    const saved = await changeCategory(props.category, edits);
    const current = categories.value ?? [];
    await show(current.map((category) => (category.id === saved.id ? saved : category)));
  } catch (failure) {
    if (isRefusal(failure, "STATUS_CATEGORY_CHANGED")) await show(await loadCategories());
    throw failure;
  } finally {
    await nextTick();
  }
}

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  if (!isEdited.value) return;
  try {
    await save(change);
  } catch (failure) {
    if (!isRefusal(failure, "NOT_FOUND")) throw failure;
    // The form is gone after the reload, and then says nothing any more.
    emit("gone");
    await reload();
    return;
  }
  emit("saved", props.category.name);
  // The user may have gone on while the request was on its way.
  if (!isEdited.value) emit("close");
});
const { name: nameError, color: colorError, problem: refusal } = useStatusCategoryErrors(error);
const problem = computed(
  () => refusal.value ?? (isContested.value ? messages.value.edit.changedMeanwhile : undefined),
);
</script>

<template>
  <!-- The API validates the fields, so the browser's own messages are turned off. -->
  <form class="space-y-5" novalidate @submit.prevent="submit">
    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>
    <StatusCategoryFields
      v-model="content"
      :name-error="nameError"
      :color-error="colorError"
      :stored="contested"
    />
    <div class="flex flex-wrap gap-2">
      <Button
        type="submit"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting || !isEdited"
      >
        {{ isSubmitting ? messages.edit.submitting : messages.edit.submit }}
      </Button>
      <Button type="button" variant="outline" class="touch-target" @click="emit('close')">
        {{ common.cancel }}
      </Button>
    </div>
  </form>
</template>
