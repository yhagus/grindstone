<script setup lang="ts">
import type { components } from "~/generated/api";

defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();
</script>

<template>
  <CredentialManager :workspace="workspace" />
</template>
