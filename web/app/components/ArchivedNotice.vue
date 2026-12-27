<script setup lang="ts">
import { Archive } from "@lucide/vue";

import { projectMessages } from "~/messages/projects";

/**
 * Says on a page of the project, or of something in it, that the project is archived and what that means.
 * Whoever may end that finds the button here.
 */
const props = defineProps<{ projectId: string; archivedAt: string }>();

const messages = useMessages(projectMessages);
const { formatDate } = useDates();
const { tree } = useWorkspaceTree();
const { listActions } = useTreeActions();

const unarchive = computed(() => {
  const project = tree.value?.find(props.projectId);
  return project && listActions(project).find(({ id }) => id === "unarchive");
});
</script>

<template>
  <!-- It belongs to the page. Only what happens while it is open is an alert. -->
  <Alert role="note">
    <Archive aria-hidden="true" />
    <AlertTitle class="line-clamp-none">
      {{ messages.archive.title(formatDate(archivedAt)) }}
    </AlertTitle>
    <AlertDescription class="space-y-3">
      <p>{{ messages.archive.detail }}</p>
      <Button
        v-if="unarchive"
        variant="outline"
        size="sm"
        class="touch-target text-foreground"
        aria-haspopup="dialog"
        @click="unarchive.run"
      >
        {{ unarchive.label }}
      </Button>
    </AlertDescription>
  </Alert>
</template>
