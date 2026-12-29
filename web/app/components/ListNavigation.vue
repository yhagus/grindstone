<script setup lang="ts">
import { fieldSettingsMessages } from "~/messages/fieldSettings";
import { recurringWorkItemMessages } from "~/messages/recurringWorkItems";

/** Links between the pages of a list. */
const props = defineProps<{ workspaceSlug: string; listId: string }>();

const messages = useMessages(fieldSettingsMessages);
const recurringTexts = useMessages(recurringWorkItemMessages);
const { tree } = useWorkspaceTree();
const canManageRecurring = computed(() =>
  tree.value?.find(props.listId)?.permissions.includes(MANAGE_RECURRING_WORK_ITEMS),
);
const links = computed(() => {
  const path = toNodePath(props.workspaceSlug, "list", props.listId);
  const { list, title } = messages.value.listPage;
  return [
    { path, label: list },
    { path: `${path}/fields`, label: title },
    ...(canManageRecurring.value
      ? [{ path: `${path}/recurring-work-items`, label: recurringTexts.value.title }]
      : []),
  ];
});
</script>

<template>
  <SectionNavigation :label="messages.listPage.navigation" :links="links" />
</template>
