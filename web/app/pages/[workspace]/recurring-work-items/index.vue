<script setup lang="ts">
import type { components } from "~/generated/api";
import { recurringWorkItemMessages } from "~/messages/recurringWorkItems";

defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  tree: WorkspaceTree;
}>();

const messages = useMessages(recurringWorkItemMessages);
</script>

<template>
  <div class="space-y-6">
    <PageHeading :title="messages.title" :detail="messages.detail(workspace.name)" />
    <RecurringWorkItemList :workspace="workspace" :tree="tree" />
  </div>
</template>
