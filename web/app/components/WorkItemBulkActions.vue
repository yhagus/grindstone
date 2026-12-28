<script setup lang="ts">
import type { components } from "~/generated/api";
import { workItemEditMessages } from "~/messages/workItemEdits";
import { workItemMoveMessages } from "~/messages/workItemMoves";
import { workItemTaskMessages } from "~/messages/workItemTasks";

/**
 * What the user can do with the work items that they chose in a list. Each further action is one more
 * button in the row. It is there as soon as it is possible with one of them, and its dialog names the others.
 */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  /** Where the list is. */
  place: QueryPlace;
  selection: WorkItemSelection;
  /** The loaded work items of the list that can be chosen. */
  selectable: readonly WorkItem[];
  rights: WorkItemRights;
  /** The one that is open beside the list, whose edits are saved first. */
  openItem?: OpenWorkItem;
  /** Whether anything that the user entered about that one is not saved. */
  hasUnsavedInput: boolean;
}>();
const emit = defineEmits<{ changed: [] }>();

const messages = useMessages(workItemMoveMessages);
const taskTexts = useMessages(workItemTaskMessages);
const editTexts = useMessages(workItemEditMessages);
const { canEditProperty } = useWorkItemContext();
const { tree } = useWorkspaceTree();
const { showDialog } = useFrameDialogs();
const pageId = useId();
const { chosen, isChosen, isFull, goneKeys, setChosen, clear, update, refresh } = props.selection;

const outcome = shallowRef<MoveOutcome>();
const taskOutcome = shallowRef<TaskOutcome>();
/** What came of the last edit of several, which leaves them chosen, and those that it went on without. */
const editOutcome = shallowRef<{ result: EditOutcome; leftOut: readonly WorkItem[] }>();
const editText = computed(() => {
  if (!editOutcome.value) return "";
  const { result, leftOut } = editOutcome.value;
  const { done, same, leftOut: notChanged } = editTexts.value;
  const sameCount = result.items.length - result.changedCount;
  return [
    done(result.changedCount),
    sameCount > 0 && same(sameCount),
    leftOut.length > 0 && notChanged(leftOut.map(({ key }) => key).join(", ")),
  ]
    .filter(Boolean)
    .join(" ");
});
const canEditAny = computed(() =>
  chosen.value.some((item) => isBulkEditable(item, canEditProperty)),
);
const immovable = computed(() => chosen.value.filter((item) => !canMoveItem(tree.value, item)));
const isPageChosen = computed({
  get: () =>
    props.selectable.length > 0 &&
    (isFull.value || props.selectable.every(({ id }) => isChosen(id))),
  set: (isChosenNow) => setChosen(props.selectable, isChosenNow),
});
const openKey = computed(() => props.openItem?.item.value?.key ?? "");

/** The tasks that are possible with at least one of the chosen work items. */
const offeredTasks = computed(() =>
  WORK_ITEM_TASKS.filter((task) =>
    chosen.value.some(
      (item) => isTaskOpen(task, item) && props.rights.can(TASK_PERMISSIONS[task], item),
    ),
  ),
);
const isNothingPossible = computed(
  () =>
    chosen.value.length > 0 &&
    offeredTasks.value.length === 0 &&
    !canEditAny.value &&
    immovable.value.length === chosen.value.length,
);

watch(chosen, (items, before) => {
  if (items.length > 0) outcome.value = undefined;
  // Those that a task left behind say nothing new.
  const isAnyAdded = items.some((item) => !before.some(({ id }) => id === item.id));
  if (isAnyAdded) taskOutcome.value = undefined;
  if (isAnyAdded || items.length === 0) editOutcome.value = undefined;
});

async function finishSaving(): Promise<void> {
  if (!props.openItem) return;
  await props.openItem.finishSaving();
  // Otherwise, the user would run into their own change.
  if (props.openItem.item.value) update(props.openItem.item.value);
}

/** Throws when the API does not say how the chosen ones are now. */
async function loadPresent(itemIds: readonly string[]): Promise<void> {
  await Promise.all([refresh(itemIds), props.openItem?.reload()]);
  emit("changed");
}

async function refreshAll(): Promise<void> {
  // Without an answer, the next request of the user finds out.
  await Promise.allSettled([refresh(), props.openItem?.reload()]);
  emit("changed");
}

async function finishMove(result: MoveOutcome): Promise<void> {
  clear();
  taskOutcome.value = undefined;
  editOutcome.value = undefined;
  outcome.value = result;
  emit("changed");
  // It can have moved too, also as a sub-item.
  await props.openItem?.reload();
}

function finishEdit(result: EditOutcome, leftOut: readonly WorkItem[]): void {
  // One that the user may not view any more has no key.
  for (const item of result.items) if (item.key) update(item);
  outcome.value = undefined;
  taskOutcome.value = undefined;
  editOutcome.value = { result, leftOut };
  emit("changed");
  void props.openItem?.reload();
}

function finishTask(result: TaskOutcome): void {
  setChosen([...result.done, ...result.gone], false);
  outcome.value = undefined;
  editOutcome.value = undefined;
  taskOutcome.value = result;
  emit("changed");
  // It can have gone along, as a sub-item.
  void props.openItem?.reload();
}
</script>

<template>
  <!-- Without an element around all of it, the row stays in sight as long as the list does. -->
  <div
    v-if="selectable.length > 0 || chosen.length > 0"
    role="group"
    :aria-label="messages.selection.title"
    class="flex flex-wrap items-center gap-x-4 gap-y-2 bg-background py-2 text-sm"
    :class="{ 'sticky top-(--bar-height) z-5 border-b': chosen.length > 0 }"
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
        v-if="canEditAny"
        type="button"
        variant="outline"
        size="sm"
        class="touch-target"
        aria-haspopup="dialog"
        @click="showDialog('edit-items')"
      >
        {{ editTexts.open }}
      </Button>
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
      <Button
        v-for="task in offeredTasks"
        :key="task"
        type="button"
        variant="outline"
        size="sm"
        class="touch-target"
        aria-haspopup="dialog"
        @click="showDialog(`${task}-items`)"
      >
        {{ taskTexts.tasks[task].open }}
      </Button>
      <Button type="button" variant="outline" size="sm" class="touch-target" @click="clear">
        {{ messages.selection.clear }}
      </Button>
    </div>
  </div>
  <p v-if="isNothingPossible" role="status" class="text-sm">{{ taskTexts.nothingPossible }}</p>
  <p v-if="goneKeys.length > 0" role="status" class="text-sm wrap-anywhere">
    {{ messages.selection.gone(goneKeys.join(", ")) }}
  </p>
  <p role="status" class="text-sm wrap-anywhere" :class="{ 'sr-only': !editText }">
    {{ editText }}
  </p>
  <WorkItemMoveNotice :outcome="outcome" />
  <WorkItemBulkEdit
    :workspace-id="workspace.id"
    :place="place"
    :items="chosen"
    :has-unsaved-input="hasUnsavedInput"
    :unsaved-text="taskTexts.unsavedOpen(openKey)"
    :finish-saving="finishSaving"
    :refresh="loadPresent"
    :finish="finishEdit"
    @leave-out="setChosen($event, false)"
  />
  <WorkItemTaskNotice
    :workspace-id="workspace.id"
    :workspace-slug="workspace.slug"
    :outcome="taskOutcome"
  />
  <WorkItemTaskDialog
    v-for="task in WORK_ITEM_TASKS"
    :key="task"
    :task="task"
    subject="items"
    :workspace-id="workspace.id"
    :items="chosen"
    :rights="rights"
    :has-unsaved-input="hasUnsavedInput"
    :unsaved-text="taskTexts.unsavedOpen(openKey)"
    :finish-saving="finishSaving"
    :send="(request) => request()"
    :refresh="refreshAll"
    :finish="finishTask"
  />
  <WorkItemMove
    dialog="move-items"
    :workspace-id="workspace.id"
    :items="chosen"
    :immovable="immovable"
    :has-unsaved-input="hasUnsavedInput"
    :unsaved-text="messages.unsavedOpen(openKey)"
    :finish-saving="finishSaving"
    :send="(request) => request()"
    :refresh="refreshAll"
    :finish="finishMove"
    @leave-out="setChosen(immovable, false)"
  />
</template>
