<script setup lang="ts">
import { automationMessages } from "~/messages/automations";
import { fieldSettingsMessages } from "~/messages/fieldSettings";

/** Links between the pages of a list. */
const props = defineProps<{ workspaceSlug: string; list: ReachedNode }>();

const messages = useMessages(fieldSettingsMessages);
const automationTexts = useMessages(automationMessages);
const links = computed(() => {
  const path = toNodePath(props.workspaceSlug, "list", props.list.id);
  const { list, title } = messages.value.listPage;
  return [
    { path, label: list },
    { path: `${path}/fields`, label: title },
    ...(canReadAutomation(props.list)
      ? [{ path: `${path}/automation`, label: automationTexts.value.title }]
      : []),
  ];
});
</script>

<template>
  <SectionNavigation :label="messages.listPage.navigation" :links="links" />
</template>
