<script setup lang="ts">
import { workItemMoveMessages } from "~/messages/workItemMoves";

/**
 * What the user can do with the work items that they chose in a list. Each further action is one more
 * button in the row, which says what it cannot do with some of the chosen ones.
 */
const props = defineProps<{
  workspaceId: string;
  selection: WorkItemSelection;
  /** The work items on the open page of the list that can be chosen. */
  selectable: readonly WorkItem[];
  /** The one that is open beside the list, whose edits are saved first. */
  openItem?: OpenWorkItem;
}>();
const emit = defineEmits<{ changed: [] }>();

const messages = useMessages(workItemMoveMessages);
const { tree } = useWorkspaceTree();
const { showDialog } = useFrameDialogs();
const pageId = useId();
const { chosen, isChosen, isFull, goneKeys, setChosen, clear, update, refresh } = props.selection;

const outcome = shallowRef<MoveOutcome>();
const immovable = computed(() => chosen.value.filter((item) => !canMoveItem(tree.value, item)));
const isPageChosen = computed({
  get: () => props.selectable.length > 0 && props.selectable.every(({ id }) => isChosen(id)),
  set: (isChosenNow) => setChosen(props.selectable, isChosenNow),
});
const openKey = computed(() => props.openItem?.item.value?.key ?? "");

watch(chosen, ({ length }) => {
  if (length > 0) outcome.value = undefined;
});

async function finishSaving(): Promise<void> {
  if (!props.openItem) return;
  await props.openItem.finishSaving();
  // Otherwise, the user would run into their own change.
  if (props.openItem.item.value) update(props.openItem.item.value);
}

async function refreshAll(): Promise<void> {
  await Promise.all([refresh(), props.openItem?.reload()]);
}

async function finishMove(result: MoveOutcome): Promise<void> {
  clear();
  outcome.value = result;
  emit("changed");
  // It can have moved too, also as a sub-item.
  await props.openItem?.reload();
}
</script>

<template>
  <!-- Without an element around all of it, the row stays in sight as long as the list does. -->
  <div
    v-if="selectable.length > 0 || chosen.length > 0"
    role="group"
    :aria-label="messages.selection.title"
    class="flex flex-wrap items-center gap-x-4 gap-y-2 bg-background py-2 text-sm"
    :class="{ 'sticky top-14 z-5 border-b': chosen.length > 0 }"
  >
    <div v-if="selectable.length > 0" class="flex items-center gap-2">
      <Checkbox :id="pageId" v-model="isPageChosen" />
      <Label :for="pageId" class="touch-target font-normal">
        {{ messages.selection.choosePage }}
      </Label>
    </div>
    <p role="status">
      {{ messages.selection.count(chosen.length) }}
      <template v-if="isFull">{{ messages.selection.full(MOST_CHOSEN_ITEMS) }}</template>
    </p>
    <div v-if="chosen.length > 0" class="flex flex-wrap gap-2">
      <Button
        v-if="immovable.length < chosen.length"
        type="button"
        size="sm"
        class="touch-target"
        aria-haspopup="dialog"
        @click="showDialog('move-items')"
      >
        {{ messages.open }}
      </Button>
      <Button type="button" variant="outline" size="sm" class="touch-target" @click="clear">
        {{ messages.selection.clear }}
      </Button>
    </div>
  </div>
  <p v-if="immovable.length > 0" class="text-sm wrap-anywhere">
    {{ messages.immovable(immovable.map(({ key }) => key).join(", ")) }}
  </p>
  <p v-if="goneKeys.length > 0" role="status" class="text-sm wrap-anywhere">
    {{ messages.selection.gone(goneKeys.join(", ")) }}
  </p>
  <WorkItemMoveNotice :outcome="outcome" />
  <WorkItemMove
    dialog="move-items"
    :workspace-id="workspaceId"
    :items="chosen"
    :immovable="immovable"
    :has-unsaved-edits="openItem?.hasUnsavedEdits.value ?? false"
    :unsaved-text="messages.unsavedOpen(openKey)"
    :finish-saving="finishSaving"
    :send="(request) => request()"
    :refresh="refreshAll"
    :finish="finishMove"
    @leave-out="setChosen(immovable, false)"
  />
</template>
