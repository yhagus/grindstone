<script setup lang="ts">
import type { components } from "~/generated/api";
import { automationMessages } from "~/messages/automations";

defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const route = useRoute();
const messages = useMessages(automationMessages);
</script>

<template>
  <TreeNodePage
    v-slot="{ node }"
    kind="list"
    :node-id="String(route.params.list)"
    :workspace-slug="workspace.slug"
    :subpage="{ label: messages.title, path: '/automation' }"
  >
    <ListNavigation :workspace-slug="workspace.slug" :list="node" />
    <p class="max-w-3xl text-muted-foreground">{{ messages.detail.list }}</p>
    <AutomationRules :key="node.id" :workspace="workspace" :place="{ kind: 'list', id: node.id }" />
  </TreeNodePage>
</template>
