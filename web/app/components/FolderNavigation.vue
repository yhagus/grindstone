<script setup lang="ts">
import { automationMessages } from "~/messages/automations";

/** Links between the pages of a folder, for those who may open more than one. */
const props = defineProps<{ workspaceSlug: string; folder: ReachedNode }>();

const messages = useMessages(automationMessages);
const links = computed(() => {
  const path = toNodePath(props.workspaceSlug, "folder", props.folder.id);
  const overview = { path, label: messages.value.folderPage.folder };
  if (!canReadAutomation(props.folder)) return [overview];
  return [overview, { path: `${path}/automation`, label: messages.value.title }];
});
</script>

<template>
  <SectionNavigation :label="messages.folderPage.navigation" :links="links" />
</template>
