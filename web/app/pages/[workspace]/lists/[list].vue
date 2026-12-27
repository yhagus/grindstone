<script setup lang="ts">
import type { components } from "~/generated/api";
import { treeMessages } from "~/messages/tree";

defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const route = useRoute();
const messages = useMessages(treeMessages);
</script>

<template>
  <TreeNodePage kind="list" :node-id="String(route.params.list)" :workspace-slug="workspace.slug">
    <div class="max-w-2xl space-y-2 rounded-lg border border-dashed p-6">
      <h2 class="font-semibold">{{ messages.list.emptyTitle }}</h2>
      <p class="text-sm text-muted-foreground">{{ messages.list.emptyDetail }}</p>
    </div>
  </TreeNodePage>
</template>
