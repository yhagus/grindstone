<script setup lang="ts">
import type { components } from "~/generated/api";
import { intakeMessages } from "~/messages/intake";

const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  project: PlanningProject;
}>();

const messages = useMessages(intakeMessages);
const canManage = computed(() => props.project.permissions.includes("intake.manage"));
</script>

<template>
  <IntakeFormList v-if="canManage" :workspace="workspace" :project="project" />
  <IntakeUnavailable
    v-else
    :title="messages.forms.title"
    :detail="messages.forms.notPermitted"
    :intake-path="toIntakePath(workspace.slug, project)"
  />
</template>
