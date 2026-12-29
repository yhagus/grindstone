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
    kind="folder"
    :node-id="String(route.params.folder)"
    :workspace-slug="workspace.slug"
    :subpage="{ label: messages.title, path: '/automation' }"
  >
    <FolderNavigation :workspace-slug="workspace.slug" :folder="node" />
    <p class="max-w-3xl text-muted-foreground">{{ messages.detail.folder }}</p>
    <AutomationRules
      :key="node.id"
      :workspace="workspace"
      :place="{ kind: 'folder', id: node.id }"
    />
  </TreeNodePage>
</template>
