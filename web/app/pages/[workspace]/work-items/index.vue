<script setup lang="ts">
import type { components } from "~/generated/api";
import { workItemCreationMessages } from "~/messages/workItemCreation";
import { workItemMessages } from "~/messages/workItems";

defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const messages = useMessages(workItemMessages);
const creationTexts = useMessages(workItemCreationMessages);
useHead({ title: () => messages.value.title });
</script>

<template>
  <div class="space-y-4">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <div>
        <h1 class="text-2xl font-semibold tracking-tight">{{ messages.title }}</h1>
        <p class="mt-1 text-sm text-muted-foreground">{{ messages.detail(workspace.name) }}</p>
      </div>
      <NuxtLink
        :to="toDraftsPath(workspace.slug)"
        class="inline-flex touch-target items-center rounded-sm text-sm font-medium underline underline-offset-4"
      >
        {{ creationTexts.drafts.show }}
      </NuxtLink>
    </div>
    <WorkItemList :workspace="workspace" />
  </div>
</template>
