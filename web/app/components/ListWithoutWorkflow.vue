<script setup lang="ts">
import { workItemMessages } from "~/messages/workItems";

/** Says why nobody can create a work item in the list, and leads to the choice of a workflow. */
const props = defineProps<{ listId: string }>();

const messages = useMessages(workItemMessages);
const { tree } = useWorkspaceTree();
const { openTreeDialog } = useTreeDialog();
const titleId = useId();

const canChoose = computed(() => {
  const list = tree.value?.find(props.listId);
  return Boolean(tree.value && list && isPermitted(tree.value, list, "list.update"));
});
</script>

<template>
  <section :aria-labelledby="titleId" class="max-w-2xl space-y-3 rounded-lg border p-5">
    <h2 :id="titleId" class="font-semibold">{{ messages.withoutWorkflow.title }}</h2>
    <p class="text-sm text-muted-foreground">{{ messages.withoutWorkflow.detail }}</p>
    <Button
      v-if="canChoose"
      type="button"
      class="touch-target"
      aria-haspopup="dialog"
      @click="openTreeDialog('choose-workflow', listId)"
    >
      {{ messages.withoutWorkflow.choose }}
    </Button>
    <p v-else class="text-sm">{{ messages.withoutWorkflow.ask }}</p>
  </section>
</template>
