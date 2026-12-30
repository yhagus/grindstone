<script setup lang="ts">
import type { components } from "~/generated/api";

defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  project: PlanningProject;
}>();
</script>

<template>
  <IntakeStart :workspace="workspace" :project="project" />
</template>
