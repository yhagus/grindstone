<script setup lang="ts">
import { buttonVariants } from "~/components/ui/button";
import type { components } from "~/generated/api";
import { workItemMessages } from "~/messages/workItems";
import { workItemTaskMessages } from "~/messages/workItemTasks";

/** Stands in the place of the open work item after the user moved it to the Trash, and leads there. */
defineProps<{ workspace: components["schemas"]["v1WorkspaceView"]; item: WorkItem }>();

const messages = useMessages(workItemTaskMessages);
const itemTexts = useMessages(workItemMessages);
const frame = useTemplateRef("frame");

// The button that had the focus is gone with the work item.
onMounted(() => frame.value?.focus());
</script>

<template>
  <div ref="frame" tabindex="-1" class="space-y-4 outline-none">
    <h1 class="text-xl font-semibold wrap-anywhere">
      {{ messages.tasks.trash.doneOne(nameWorkItem(item)) }}
    </h1>
    <WorkItemTrashDeadline :workspace-id="workspace.id" />
    <div class="flex flex-wrap gap-2">
      <NuxtLink :to="`/${workspace.slug}/trash`" :class="buttonVariants({ class: 'touch-target' })">
        {{ messages.trash.open }}
      </NuxtLink>
      <NuxtLink
        :to="`/${workspace.slug}/work-items`"
        :class="buttonVariants({ variant: 'outline', class: 'touch-target' })"
      >
        {{ itemTexts.details.unavailable.back }}
      </NuxtLink>
    </div>
  </div>
</template>
