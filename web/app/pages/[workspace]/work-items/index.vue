<script setup lang="ts">
import type { components } from "~/generated/api";
import { workItemMessages } from "~/messages/workItems";

defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const messages = useMessages(workItemMessages);
useHead({ title: () => messages.value.title });
</script>

<template>
  <div class="space-y-8">
    <PageHeading :title="messages.title" :detail="messages.detail(workspace.name)" />
    <WorkItemList :workspace="workspace" />
  </div>
</template>
