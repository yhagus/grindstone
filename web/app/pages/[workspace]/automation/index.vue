<script setup lang="ts">
import type { components } from "~/generated/api";
import { automationMessages } from "~/messages/automations";

defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const messages = useMessages(automationMessages);
useHead({ title: () => messages.value.title });
</script>

<template>
  <div class="space-y-8">
    <PageHeading :title="messages.title" :detail="messages.detail.workspace" />
    <WorkspaceAccessNotice :workspace="workspace" />
    <AutomationRules :workspace="workspace" :place="{ kind: 'workspace', id: workspace.id }" />
  </div>
</template>
