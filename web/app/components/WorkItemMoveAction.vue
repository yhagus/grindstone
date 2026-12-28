<script setup lang="ts">
import { workItemMoveMessages } from "~/messages/workItemMoves";

/** The button that moves the open work item to another list, for whoever may take it out of its own. */
const props = defineProps<{
  workspaceId: string;
  openItem: OpenWorkItem;
  item: WorkItem;
  finish: (outcome: MoveOutcome) => void;
}>();

const messages = useMessages(workItemMoveMessages);
const { tree } = useWorkspaceTree();
const { showDialog } = useFrameDialogs();
/** The choices for the move belong to the page too, but must not block the move itself. */
const hasOtherInput = reportUnsavedEdits(collectUnsavedEdits());

const canMove = computed(() => canMoveItem(tree.value, props.item));
</script>

<template>
  <div class="space-y-3 empty:hidden">
    <Button
      v-if="canMove"
      type="button"
      variant="outline"
      size="sm"
      class="touch-target"
      aria-haspopup="dialog"
      @click="showDialog('move-item')"
    >
      {{ messages.open }}
    </Button>
    <WorkItemMove
      dialog="move-item"
      :workspace-id="workspaceId"
      :items="[item]"
      :immovable="canMove ? [] : [item]"
      :has-unsaved-input="hasOtherInput"
      :unsaved-text="messages.unsaved"
      :finish-saving="openItem.finishSaving"
      :send="openItem.changeBeside"
      :refresh="openItem.reload"
      :finish="finish"
    />
  </div>
</template>
