<script setup lang="ts">
import type { components } from "~/generated/api";

const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

useHead({ title: () => props.workspace.name });
</script>

<template>
  <div class="space-y-2">
    <h1 class="text-3xl font-semibold tracking-tight wrap-anywhere">{{ workspace.name }}</h1>
    <p class="wrap-anywhere text-muted-foreground">/{{ workspace.slug }}</p>
  </div>
</template>
