<script setup lang="ts">
import { fieldSettingsMessages } from "~/messages/fieldSettings";

/** Links between the pages of a list. */
const props = defineProps<{ workspaceSlug: string; listId: string }>();

const messages = useMessages(fieldSettingsMessages);
const links = computed(() => {
  const path = toNodePath(props.workspaceSlug, "list", props.listId);
  const { list, title } = messages.value.listPage;
  return [
    { path, label: list },
    { path: `${path}/fields`, label: title },
  ];
});
</script>

<template>
  <SectionNavigation :label="messages.listPage.navigation" :links="links" />
</template>
