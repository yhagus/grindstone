<script setup lang="ts">
import type { components } from "~/generated/api";
import { commonMessages } from "~/messages/common";
import { workItemSettingsMessages } from "~/messages/workItemSettings";

defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  canManage: boolean;
}>();

const messages = useMessages(workItemSettingsMessages);
const common = useMessages(commonMessages);
useHead({ title: () => messages.value.templates.title });
const hasUnsavedEdits = collectUnsavedEdits();
</script>

<template>
  <div>
    <WorkItemTemplateSettings v-if="canManage" :workspace="workspace" />
    <!-- The API shows the templates only to those who manage them, and to creators in a list. -->
    <p v-else>{{ messages.templates.notPermitted }}</p>
    <LeaveConfirmation :is-edited="hasUnsavedEdits" :detail="common.leave.unsaved" />
  </div>
</template>
