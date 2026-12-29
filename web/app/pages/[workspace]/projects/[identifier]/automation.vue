<script setup lang="ts">
import type { components } from "~/generated/api";
import { automationMessages } from "~/messages/automations";

const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  project: Project;
}>();

const messages = useMessages(automationMessages);
useHead({ title: () => `${messages.value.title}: ${props.project.name}` });
</script>

<template>
  <div class="space-y-8">
    <PageHeading :title="messages.title" :detail="messages.detail.project" />
    <ProjectAccessNotice :workspace-id="workspace.id" :project="project" />
    <AutomationRules :workspace="workspace" :place="{ kind: 'project', id: project.id }" />
  </div>
</template>
