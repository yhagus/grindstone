<script setup lang="ts">
import type { components } from "~/generated/api";
import { automationRunMessages } from "~/messages/automationRuns";

/** What automation rules did about the open work item, for those who may see the rules of its list. */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  item: WorkItem;
}>();

const messages = useMessages(automationRunMessages);
const history = useAutomationRuns(props.workspace.id, { kind: "work_item", id: props.item.id });
</script>

<template>
  <WorkItemSection
    :workspace-id="workspace.id"
    name="automation_runs"
    :title="messages.history.title"
  >
    <p class="text-sm text-muted-foreground">{{ messages.history.ofItem }}</p>
    <AutomationRunList :workspace-slug="workspace.slug" :history="history" subject="work_item" />
  </WorkItemSection>
</template>
