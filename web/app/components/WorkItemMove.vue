<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { workItemMoveMessages } from "~/messages/workItemMoves";

/**
 * The dialog that moves `items` to another list. Open it with `showDialog()`. Keep this on the page also
 * while the user may not move anything: it holds what they entered, which outlives the dialog, and says so
 * when that is lost.
 */
const props = defineProps<{
  dialog: "move-item" | "move-items";
  workspaceId: string;
  items: readonly WorkItem[];
  /** Those of `items` that the user may not move. */
  immovable: readonly WorkItem[];
  /** Whether input in a work item is not saved, apart from this move, and what to tell the user about it. */
  hasUnsavedInput: boolean;
  unsavedText: string;
  finishSaving: () => Promise<void>;
  send: <Result>(request: () => Promise<Result>) => Promise<Result>;
  refresh: () => Promise<void>;
  /** The work item can be out of sight after the move, and this with it, so no event could arrive. */
  finish: (outcome: MoveOutcome) => void;
}>();
/** The user goes on without the work items that they may not move. */
const emit = defineEmits<{ leaveOut: [] }>();

const messages = useMessages(workItemMoveMessages);
const { useDialogModel, returnFocus } = useFrameDialogs();

const isOpen = useDialogModel(props.dialog);
/** Whether edits of the work item are still on their way to the API. */
const isSaving = ref(false);

const move = useWorkItemMove(props.workspaceId, {
  readItems: () => props.items,
  isShown: () => isOpen.value,
  finishSaving: () => props.finishSaving(),
  hasUnsavedInput: () => props.hasUnsavedInput,
  send: (request) => props.send(request),
  refresh: () => props.refresh(),
  finish(outcome) {
    props.finish(outcome);
    isOpen.value = false;
  },
});
const { decisions, hasDecisions, discardDecisions, error, isSubmitting } = move;
reportUnsavedEdits(hasDecisions);

const explain = useWorkItemMoveRefusals({
  canLeave: () => props.immovable.length === 0,
  canEnter: () => !move.isDestinationLost.value,
});
const problem = computed(() => (error.value ? explain(error.value) : undefined));

const title = computed(() => {
  const { one, many } = messages.value.title;
  const [first] = props.items;
  return first && props.dialog === "move-item" ? one(first.key) : many(props.items.length);
});
const isUnsaved = computed(() => props.hasUnsavedInput && !isSaving.value);
const canLeaveOut = computed(() => props.immovable.length < props.items.length);

/** What the user entered for a move that they may no longer make. */
const isInputLost = computed(
  () =>
    props.items.length > 0 &&
    !isSubmitting.value &&
    !canLeaveOut.value &&
    Object.values(decisions.value.values).some((value) => value !== null),
);

watch(isOpen, async (isOpening) => {
  if (!isOpening) return move.forgetRefusal();
  isSaving.value = true;
  await props.finishSaving();
  isSaving.value = false;
});

onBeforeUnmount(() => {
  isOpen.value = false;
});
</script>

<template>
  <div class="space-y-3 empty:hidden">
    <Dialog v-model:open="isOpen">
      <DialogContent class="max-w-2xl" @close-auto-focus="returnFocus">
        <div class="space-y-2">
          <DialogTitle class="wrap-anywhere">{{ title }}</DialogTitle>
          <DialogDescription>{{ messages.detail }}</DialogDescription>
        </div>
        <p v-if="items.length === 0" role="status" class="text-sm">{{ messages.nothingChosen }}</p>
        <Alert v-else-if="isUnsaved" variant="destructive">
          <CircleAlert aria-hidden="true" />
          <AlertDescription>{{ unsavedText }}</AlertDescription>
        </Alert>
        <!-- After the move, the user may have no right to move them once more. -->
        <template v-else-if="immovable.length > 0 && !isSubmitting">
          <Alert variant="destructive">
            <CircleAlert aria-hidden="true" />
            <AlertDescription class="wrap-anywhere">
              {{ messages.immovable(immovable.map(({ key }) => key).join(", ")) }}
            </AlertDescription>
          </Alert>
          <Button
            v-if="canLeaveOut"
            type="button"
            variant="outline"
            class="touch-target justify-self-start"
            @click="emit('leaveOut')"
          >
            {{ messages.leaveOut }}
          </Button>
          <WorkItemMoveLostInput
            v-if="isInputLost"
            :workspace-id="workspaceId"
            :values="decisions.values"
            @discard="discardDecisions"
          />
        </template>
        <WorkItemMoveForm v-else :move="move" :items="items" :explain="explain" />
      </DialogContent>
    </Dialog>
    <template v-if="!isOpen">
      <WorkItemMoveLostInput
        v-if="isInputLost"
        :workspace-id="workspaceId"
        :values="decisions.values"
        @discard="discardDecisions"
      />
      <!-- The user closed the dialog before the answer arrived. -->
      <p v-else-if="problem && !isSubmitting" role="alert" class="text-sm text-destructive">
        {{ problem }}
      </p>
    </template>
  </div>
</template>
