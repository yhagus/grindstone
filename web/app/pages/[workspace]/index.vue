<script setup lang="ts">
import type { components } from "~/generated/api";

const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const { replaceWorkspace } = useWorkspaceAddress();
const { data: profile, error, refresh } = useProfile();

const isOwner = computed(() => profile.value?.id === props.workspace.ownerId);
</script>

<template>
  <div class="space-y-8">
    <div class="space-y-2">
      <h1 class="text-3xl font-semibold tracking-tight wrap-anywhere">{{ workspace.name }}</h1>
      <p class="wrap-anywhere text-muted-foreground">/{{ workspace.slug }}</p>
    </div>
    <LoadFailure v-if="error" :error="error.cause" @retry="refresh()" />
    <WorkspaceSettingsForm v-else-if="isOwner" :workspace="workspace" @saved="replaceWorkspace" />
  </div>
</template>
