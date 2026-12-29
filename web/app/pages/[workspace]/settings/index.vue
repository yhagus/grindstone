<script setup lang="ts">
import type { components } from "~/generated/api";

defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const { replaceWorkspace } = useWorkspaceAddress();
</script>

<template>
  <WorkspaceSettingsForm :workspace="workspace" @changed="replaceWorkspace" />
</template>
