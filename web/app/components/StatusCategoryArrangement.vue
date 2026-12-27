<script setup lang="ts">
import { statusCategoryMessages } from "~/messages/statusCategories";

/** The status categories for those who manage them: each can be edited, deleted and moved. */
const props = defineProps<{ workspaceId: string }>();

const messages = useMessages(statusCategoryMessages);
const { describeApiError } = useApiErrorMessages();
const { categories, show } = useStatusCategories(props.workspaceId);
const { arranged, isEdited, isSaved, move, save, discard } = useStatusCategoryOrder(
  props.workspaceId,
);
const { isSubmitting, error, submit } = useFormSubmission(save);
reportUnsavedEdits(isEdited);

/** What happened to a category last, which is read out. */
const outcome = shallowRef<{ kind: "saved" | "removed" | "gone"; name: string }>();
const notice = computed(() => {
  if (!outcome.value) return "";
  const { kind, name } = outcome.value;
  return kind === "saved" ? messages.value.edit.saved(name) : messages.value.remove[kind](name);
});

const items = computed(() =>
  arranged.value.map((category) => ({ id: category.id, label: category.name, category })),
);
const problem = computed(() => {
  if (!error.value) return undefined;
  return isRefusal(error.value, "STATUS_CATEGORY_CHANGED")
    ? messages.value.list.changedMeanwhile
    : describeApiError(error.value);
});

function handleSaved(saved: StatusCategory): void {
  const current = categories.value ?? [];
  void show(current.map((category) => (category.id === saved.id ? saved : category)));
  outcome.value = { kind: "saved", name: saved.name };
}

function handleDeletion(kind: "removed" | "gone", { name }: StatusCategory): void {
  outcome.value = { kind, name };
}

function handleDiscard(): void {
  discard();
  error.value = undefined;
}
</script>

<template>
  <div class="space-y-4">
    <p role="status" :class="notice ? 'text-sm wrap-anywhere' : 'sr-only'">{{ notice }}</p>
    <ArrangeableList
      :title="messages.list.order"
      :items="items"
      :empty="messages.list.empty"
      @move="move"
    >
      <template #label="{ item }">
        <StatusCategoryLabel :category="item.category" />
      </template>
      <template #below="{ item }">
        <StatusCategoryActions
          class="mt-1 ml-5"
          :workspace-id="workspaceId"
          :category="item.category"
          @saved="handleSaved"
          @removed="handleDeletion('removed', item.category)"
          @gone="handleDeletion('gone', item.category)"
        />
      </template>
    </ArrangeableList>

    <OrderControls
      v-if="items.length > 1"
      :is-edited="isEdited"
      :is-saved="isSaved"
      :is-submitting="isSubmitting"
      :problem="problem"
      @submit="submit"
      @discard="handleDiscard"
    />
  </div>
</template>
