<script setup lang="ts">
import type { components } from "~/generated/api";
import { myWorkMessages } from "~/messages/myWork";

/** The personal work of the user in the workspace, over all of its projects. `?work=` names the open group. */
defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const messages = useMessages(myWorkMessages);
useHead({ title: () => messages.value.title });
</script>

<template>
  <div class="space-y-4">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight">
        {{ messages.title }}
      </h1>
      <p class="mt-1 text-sm text-muted-foreground">
        {{ messages.detail(workspace.name) }}
      </p>
    </div>
    <WorkItemList :workspace="workspace" :place="{ inMyWork: true }" />
  </div>
</template>
