<script setup lang="ts">
import { buttonVariants } from "~/components/ui/button";
import { statusCategoryMessages } from "~/messages/statusCategories";

/** Edits and deletes one status category, in the place of its buttons. */
const props = defineProps<{ workspaceId: string; category: StatusCategory }>();
const emit = defineEmits<{
  saved: [category: StatusCategory];
  removed: [];
  /** Somebody else deleted it. */
  gone: [];
}>();

const messages = useMessages(statusCategoryMessages);
const { reload } = useStatusCategories(props.workspaceId);
const { deleteCategory } = useStatusCategoryRequests(props.workspaceId);
const trigger = useTemplateRef("trigger");
const panel = useTemplateRef("panel");
const { isOpen, open, close } = useInlinePanel(panel, trigger, (opened) =>
  opened.querySelector("input")?.select(),
);

async function remove(): Promise<void> {
  try {
    await deleteCategory(props.category.id);
  } catch (error) {
    // Somebody deleted it in the meantime, which is what the user wanted.
    if (!isRefusal(error, "NOT_FOUND")) throw error;
  }
  // The row is gone after the reload, and then says nothing any more.
  emit("removed");
  await reload();
}

function explainRemoval(error: unknown): string | undefined {
  return isRefusal(error, "STATUS_CATEGORY_IN_USE") ? messages.value.remove.inUse : undefined;
}
</script>

<template>
  <div
    v-if="isOpen"
    ref="panel"
    role="group"
    :aria-label="messages.edit.title(category.name)"
    class="max-w-lg rounded-md border p-3"
  >
    <StatusCategoryForm
      :workspace-id="workspaceId"
      :category="category"
      @saved="emit('saved', $event)"
      @gone="emit('gone')"
      @close="close"
    />
  </div>
  <div v-else class="flex flex-wrap items-start gap-2">
    <button
      ref="trigger"
      type="button"
      :aria-label="`${messages.edit.open}: ${category.name}`"
      :class="buttonVariants({ variant: 'outline', size: 'sm', class: 'touch-target' })"
      @click="open"
    >
      {{ messages.edit.open }}
    </button>
    <RowAction
      :label="messages.remove.submit"
      :subject="category.name"
      :question="messages.remove.question(category.name)"
      :run="remove"
      :explain="explainRemoval"
    />
  </div>
</template>
