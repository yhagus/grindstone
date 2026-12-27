<script setup lang="ts">
import { workflowMessages } from "~/messages/workflows";

/** Says that a status needs a category while the workspace has none, and leads to where to create one. */
defineProps<{ workspaceSlug: string }>();

const messages = useMessages(workflowMessages);
</script>

<template>
  <p class="text-sm">
    {{ messages.categories.missing }}
    <NuxtLink
      :to="`/${workspaceSlug}/workflows/categories`"
      class="inline-flex touch-target items-center rounded-sm underline underline-offset-4"
    >
      {{ messages.categories.open }}
    </NuxtLink>
  </p>
</template>
