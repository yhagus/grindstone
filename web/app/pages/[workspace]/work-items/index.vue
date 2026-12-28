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
  <div class="space-y-8">
    <PageHeading :title="messages.title" :detail="messages.detail(workspace.name)" />
    <NuxtLink
      :to="toDraftsPath(workspace.slug)"
      class="inline-flex touch-target items-center rounded-sm text-sm font-medium underline underline-offset-4"
    >
      {{ creationTexts.drafts.show }}
    </NuxtLink>
    <WorkItemList :workspace="workspace" />
  </div>
</template>
