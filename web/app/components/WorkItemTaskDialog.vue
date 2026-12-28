<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { workItemTaskMessages } from "~/messages/workItemTasks";

/**
 * Asks before `items` are archived, brought back or moved to the Trash, and does it. Open it with
 * `showDialog()` under the name of the task and of what it is about. Those that failed stay in `items`, with
 * the reason, here and, once it is closed, on the page.
 */
const props = defineProps<{
  task: WorkItemTask;
  /** The open work item, or those chosen in a list. */
  subject: "item" | "items";
  workspaceId: string;
  items: readonly WorkItem[];
  rights: WorkItemRights;
  /** Whether input in a work item is not saved, and what to tell the user about it. */
  hasUnsavedInput: boolean;
  unsavedText: string;
  finishSaving: () => Promise<void>;
  send: <Result>(request: () => Promise<Result>) => Promise<Result>;
  refresh: () => Promise<void>;
  /** The work item is out of sight after a deletion, and this with it, so no event could arrive. */
  finish: (outcome: TaskOutcome) => void;
}>();
/** The dialog is closed, and the button that opened it is gone. */
const emit = defineEmits<{ focusLost: [] }>();

const messages = useMessages(workItemTaskMessages);
const { useDialogModel, returnFocus } = useFrameDialogs();
const isOpen = useDialogModel(`${props.task}-${props.subject}`);

const permitted = computed(() => props.items.filter(isPossible));
const excluded = computed(() => props.items.filter((item) => !isPossible(item)));

const { isRunning, handledCount, failures, forgetFailures, run } = useWorkItemTask(
  props.workspaceId,
  props.task,
  {
    readItems: () => permitted.value,
    finishSaving: () => props.finishSaving(),
    hasUnsavedInput: () => props.hasUnsavedInput,
    send: (request) => props.send(request),
    refresh: () => props.refresh(),
    finish: (outcome) => props.finish(outcome),
  },
);
/** How many work items the run is about. The others leave `items` while it goes on. */
const runCount = ref(0);
/** Whether the user tried it, so that the notice about their input appears. */
const wasTried = ref(false);

const texts = computed(() => messages.value.tasks[props.task]);
const title = computed(() => {
  const [first] = props.items;
  const { one, many } = texts.value;
  return first && props.subject === "item" ? one(first.key) : many(permitted.value.length);
});
const isBlocked = computed(() => wasTried.value && props.hasUnsavedInput && !isRunning.value);
/** Without those that the user no longer chose. */
const shownFailures = computed(() =>
  failures.value.filter((failure) => props.items.some(({ id }) => id === failure.item.id)),
);

function isPossible(item: WorkItem): boolean {
  return isTaskOpen(props.task, item) && props.rights.can(TASK_PERMISSIONS[props.task], item);
}

async function submit(): Promise<void> {
  if (isRunning.value) return;
  runCount.value = permitted.value.length;
  wasTried.value = true;
  if (await run()) isOpen.value = false;
}

/** It stays open while it runs, so that nobody types into something that is about to go. */
function toggle(isOpening: boolean): void {
  if (!isRunning.value) isOpen.value = isOpening;
}

function handleCloseFocus(event: Event): void {
  returnFocus(event);
  const { activeElement, body } = document;
  if (activeElement === body || activeElement?.id === "main-content") emit("focusLost");
}

watch(isOpen, (isOpening) => {
  if (!isOpening || isRunning.value) return;
  forgetFailures();
  wasTried.value = false;
});

onBeforeUnmount(() => {
  isOpen.value = false;
});
</script>

<template>
  <div class="empty:hidden">
    <Dialog :open="isOpen" @update:open="toggle">
      <DialogContent @close-auto-focus="handleCloseFocus">
        <div class="space-y-2 pr-8">
          <DialogTitle class="wrap-anywhere">{{ title }}</DialogTitle>
          <DialogDescription>{{ texts.effect }}</DialogDescription>
        </div>
        <ChosenWorkItems v-if="subject === 'items' && !isRunning" :items="permitted" />
        <WorkItemTrashDeadline v-if="task === 'trash'" :workspace-id="workspaceId" />
        <p v-if="excluded.length > 0 && !isRunning" class="text-sm wrap-anywhere">
          {{ texts.excluded(excluded.map(({ key }) => key).join(", ")) }}
        </p>
        <WorkItemTaskFailures
          v-if="!isRunning"
          :failures="shownFailures"
          :is-single="subject === 'item'"
        />
        <Alert v-if="isBlocked" variant="destructive">
          <CircleAlert aria-hidden="true" />
          <AlertDescription>{{ unsavedText }}</AlertDescription>
        </Alert>
        <p v-if="isRunning && runCount > 1" role="status" class="text-sm">
          {{ messages.progress(handledCount, runCount) }}
        </p>
        <Button
          v-if="permitted.length > 0 || isRunning"
          type="button"
          :variant="task === 'trash' ? 'destructive' : 'default'"
          class="touch-target justify-self-start aria-disabled:opacity-50"
          :aria-disabled="isRunning"
          @click="submit"
        >
          {{ isRunning ? texts.submitting : texts.open }}
        </Button>
        <p v-else role="status" class="text-sm">{{ messages.nothingPossible }}</p>
      </DialogContent>
    </Dialog>
    <WorkItemTaskFailures
      v-if="!isOpen && !isRunning"
      :failures="shownFailures"
      :is-single="subject === 'item'"
    />
  </div>
</template>
