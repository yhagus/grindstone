<script setup lang="ts">
import type { components } from "~/generated/api";
import { commonMessages } from "~/messages/common";
import { intakeMessages } from "~/messages/intake";

const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  project: PlanningProject;
}>();

const messages = useMessages(intakeMessages);
const common = useMessages(commonMessages);
const hasUnsavedEdits = collectUnsavedEdits();
const canManage = computed(
  () => !props.project.archivedAt && props.project.permissions.includes("intake.manage"),
);
</script>

<template>
  <div v-if="canManage" class="space-y-8">
    <PageHeading :title="messages.create.title" :detail="messages.create.detail" />
    <IntakeFormCreation :workspace="workspace" :project="project" />
    <LeaveConfirmation :is-edited="hasUnsavedEdits" :detail="common.leave.unsaved" />
  </div>
  <IntakeUnavailable
    v-else
    :title="messages.create.title"
    :detail="project.archivedAt ? messages.create.projectArchived : messages.forms.notPermitted"
    :intake-path="toIntakePath(workspace.slug, project)"
  />
</template>
