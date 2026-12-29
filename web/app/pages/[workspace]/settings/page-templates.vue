<script setup lang="ts">
import type { components } from "~/generated/api";
import { commonMessages } from "~/messages/common";
import { pageTemplateMessages } from "~/messages/pageTemplates";

defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const messages = useMessages(pageTemplateMessages);
const common = useMessages(commonMessages);
useHead({ title: () => messages.value.title });
const hasUnsavedEdits = collectUnsavedEdits();
</script>

<template>
  <div>
    <PageTemplateSettings :workspace-id="workspace.id" />
    <LeaveConfirmation :is-edited="hasUnsavedEdits" :detail="common.leave.unsaved" />
  </div>
</template>
