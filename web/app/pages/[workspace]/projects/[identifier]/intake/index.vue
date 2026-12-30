<script setup lang="ts">
import type { components } from "~/generated/api";
import { intakeMessages } from "~/messages/intake";

const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  project: PlanningProject;
}>();

const messages = useMessages(intakeMessages);
const permissions = computed(() => props.project.permissions);
</script>

<template>
  <IntakeQueue
    v-if="permissions.includes('intake.view')"
    :workspace="workspace"
    :project="project"
  />
  <IntakeStart
    v-else-if="permissions.includes('intake.submit')"
    :workspace="workspace"
    :project="project"
  />
  <IntakeFormList
    v-else-if="permissions.includes('intake.manage')"
    :workspace="workspace"
    :project="project"
  />
  <!-- Whoever lost every permission still finds their own requests. -->
  <div v-else class="space-y-6">
    <p class="text-sm">{{ messages.notPermitted }}</p>
    <IntakeStart :workspace="workspace" :project="project" />
  </div>
</template>
