<script setup lang="ts">
import type { components } from "~/generated/api";
import { workItemMessages } from "~/messages/workItems";

const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  project: Project;
}>();

const messages = useMessages(workItemMessages);
useHead({ title: () => messages.value.project.titleOf(props.project.name) });
</script>

<template>
  <div class="space-y-8">
    <PageHeading
      :title="messages.project.title"
      :detail="messages.project.detail(project.name)"
      class="wrap-anywhere"
    />
    <WorkItemList :key="project.id" :workspace="workspace" :place="{ projectId: project.id }" />
  </div>
</template>
