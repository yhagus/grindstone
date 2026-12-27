<script setup lang="ts">
import { statusCategoryMessages } from "~/messages/statusCategories";
import { workflowMessages } from "~/messages/workflows";

/** The name of a status with its color, its category and how reports count it, in words. */
const props = defineProps<{ status: WorkflowStatus; categories?: readonly StatusCategory[] }>();

const messages = useMessages(workflowMessages);
const categoryMessages = useMessages(statusCategoryMessages);

const detail = computed(() => {
  const { effect, categoryId } = props.status;
  const category = props.categories?.find(({ id }) => id === categoryId);
  const counted = categoryMessages.value.countsAs(categoryMessages.value.effects[effect]);
  return category ? `${messages.value.status.categoryOf(category.name)} · ${counted}` : counted;
});
</script>

<template>
  <span class="flex items-baseline gap-2">
    <ColorMark :color="status.color" />
    <span class="min-w-0">
      <span class="font-medium wrap-anywhere">{{ status.name }}</span>
      <span class="block text-sm font-normal wrap-anywhere text-muted-foreground">{{
        detail
      }}</span>
    </span>
  </span>
</template>
