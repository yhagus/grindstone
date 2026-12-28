<script setup lang="ts">
import type { components } from "~/generated/api";
import { workItemMessages } from "~/messages/workItems";

/** Opens the form for a new work item from the page of a list, or says why nothing can be created there. */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  tree: WorkspaceTree;
  list: ReachedNode;
}>();

const messages = useMessages(workItemMessages);
const { openCreation } = useWorkItemCreation();
const { effective } = useListWorkflow(props.workspace.id, () => props.list);

const canCreate = computed(() => isPermitted(props.tree, props.list, "work_item.create"));
const isArchived = computed(() => findArchivedProject(props.tree, props.list) !== undefined);
</script>

<template>
  <ListWithoutWorkflow v-if="effective?.source === 'none' && !isArchived" :list-id="list.id" />
  <Button
    v-else-if="canCreate"
    type="button"
    variant="outline"
    class="touch-target"
    aria-haspopup="dialog"
    @click="openCreation({ listId: list.id })"
  >
    {{ messages.create.title }}
  </Button>
</template>
