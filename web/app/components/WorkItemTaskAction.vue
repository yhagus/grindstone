<script setup lang="ts">
import { workItemTaskMessages } from "~/messages/workItemTasks";

/**
 * The button and the dialog that archive the open work item, bring it back or move it to the Trash, for
 * whoever may do that. `<WorkItemDetails>` has one for each task.
 */
const props = defineProps<{
  task: WorkItemTask;
  workspaceId: string;
  openItem: OpenWorkItem;
  item: WorkItem;
  rights: WorkItemRights;
  /** Whether anything that the user entered about the work item is not saved. */
  hasUnsavedInput: boolean;
  finish: (outcome: TaskOutcome) => void;
}>();
const emit = defineEmits<{ focusLost: [] }>();

const messages = useMessages(workItemTaskMessages);
const { showDialog } = useFrameDialogs();

const isOffered = computed(
  () =>
    isTaskOpen(props.task, props.item) &&
    props.rights.can(TASK_PERMISSIONS[props.task], props.item),
);
</script>

<template>
  <div class="space-y-3 empty:hidden">
    <Button
      v-if="isOffered"
      type="button"
      variant="outline"
      size="sm"
      class="touch-target"
      aria-haspopup="dialog"
      @click="showDialog(`${task}-item`)"
    >
      {{ messages.tasks[task].open }}
    </Button>
    <WorkItemTaskDialog
      :task="task"
      subject="item"
      :workspace-id="workspaceId"
      :items="[item]"
      :rights="rights"
      :has-unsaved-input="hasUnsavedInput"
      :unsaved-text="messages.unsaved"
      :finish-saving="openItem.finishSaving"
      :send="openItem.changeBeside"
      :refresh="openItem.reload"
      :finish="finish"
      @focus-lost="emit('focusLost')"
    />
  </div>
</template>
