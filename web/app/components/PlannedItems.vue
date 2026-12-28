<script setup lang="ts">
import type { components } from "~/generated/api";
import { plannedItemMessages } from "~/messages/plannedItems";
import { workItemMessages } from "~/messages/workItems";

/**
 * The work items of something with which a project plans, such as a cycle, from any of its lists. They open
 * over the page as in every list. `fieldKey` names the field of a work item that holds the plan. Whoever may
 * edit it can add the work item and take it out. Each of these changes the work item, not the plan. The address
 * keeps the filter and the order.
 */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  projectId: string;
  planId: string;
  planName: string;
  /** The key of the loaded data. */
  name: string;
  /** Stands in for the list when the plan has no work items. */
  empty: string;
  fieldKey: "cycles" | "modules";
  /** Whether the plan takes changes at all. */
  isOpen: boolean;
  /** Whether another button than the one that adds work items is the primary one of the page. */
  isSecondary: boolean;
  /** Adds all of the work items or none. */
  add: (itemIds: readonly string[]) => Promise<unknown>;
  remove: (itemId: string) => Promise<void>;
  explain: (error: unknown) => string;
}>();
/** The plan has other work items, or one of them is in another state. */
const emit = defineEmits<{ changed: [] }>();
/** Says more about why nothing was added. */
defineSlots<{ refusal?(props: { error: unknown }): unknown }>();

const messages = useMessages(plannedItemMessages);
const itemTexts = useMessages(workItemMessages);
const { tree } = useWorkspaceTree();
const { entries: types } = useWorkItemTypes(props.workspace.id);
const { entries: priorities } = useWorkItemPriorities(props.workspace.id);
const mayEditSome = useFieldEditing(props.workspace.id, props.projectId, props.fieldKey);
const titleId = useId();

const catalog = computed(() => {
  const choices = [...(types.value ?? []), ...(priorities.value ?? [])];
  return new Map(choices.map((entry) => [entry.id, entry]));
});

const { expression, isUnreadable, sorts } = useWorkItemQueryAddress();
const { load, failure, problems } = useWorkItemQuery(
  props.workspace.id,
  () => ({
    place: { projectId: props.projectId },
    search: "",
    isArchived: false,
    expression: expression.value,
    sorts: sorts.value,
  }),
  { field: props.fieldKey, operator: "is_any_of", operands: [{ text: props.planId }] },
);

const frame = useTemplateRef("frame");
const pages = useTemplateRef("pages");
const addition = useTemplateRef("addition");
const openFrame = useTemplateRef("openFrame");
const items = shallowRef<readonly WorkItem[]>([]);

function focusItem(itemId: string | undefined): void {
  const link = frame.value?.querySelector<HTMLElement>(`[data-item-id="${itemId}"]`);
  (link ?? frame.value)?.focus();
}

const { openKey, selectedId, select, navigation } = useWorkItemBrowsing(
  props.workspace.id,
  items,
  focusItem,
);

function findListName(item: WorkItem): string | undefined {
  const list = tree.value?.find(item.listId);
  return list?.isPathOnly === false ? list.name : undefined;
}

function isEditable(item: WorkItem): boolean {
  return item.editableFields.includes(props.fieldKey);
}

async function refresh(): Promise<void> {
  emit("changed");
  await Promise.all([pages.value?.checkAgain(), addition.value?.checkAgain()]);
}

/** Sends a change of the work items. When one of them is open, that takes its turn with the edits there. */
async function sendChange(itemIds: readonly string[], send: () => Promise<unknown>): Promise<void> {
  const openItem = openFrame.value?.openItem;
  const openId = openItem?.item.value?.id;
  try {
    if (openItem && openId && itemIds.includes(openId)) await openItem.changeBeside(send);
    else await send();
  } finally {
    await refresh();
  }
}

const { outcome, problem, announce, runForButton } = useSectionOutcome<string>(
  frame,
  props.explain,
);

async function takeOut(item: WorkItem): Promise<string> {
  try {
    await sendChange([item.id], () => props.remove(item.id));
  } catch (error) {
    // Somebody took it out in the meantime, which is what the user wanted.
    if (!isRefusal(error, "NOT_FOUND")) throw error;
  }
  return messages.value.removed(nameWorkItem(item));
}

function handleRemoval(item: WorkItem): Promise<void> {
  return runForButton(
    () => takeOut(item),
    () => items.value.some(({ id }) => id === item.id),
  );
}

async function addAll(itemIds: readonly string[], handleAdded: () => void): Promise<void> {
  announce(undefined);
  await sendChange(itemIds, async () => {
    await props.add(itemIds);
    handleAdded();
  });
  announce(messages.value.add.added(itemIds.length));
}

defineExpose({
  /** Names what the user chose to add and did not add yet, before this component goes. */
  readChosenNames: () => addition.value?.chosenNames ?? "",
});
</script>

<template>
  <section ref="frame" tabindex="-1" :aria-labelledby="titleId" class="space-y-4 outline-none">
    <h2 :id="titleId" class="text-xl font-semibold">{{ messages.title }}</h2>
    <PlannedItemsAddition
      ref="addition"
      :workspace-id="workspace.id"
      :project-id="projectId"
      :plan-id="planId"
      :plan-name="planName"
      :can-add="isOpen && mayEditSome"
      :is-secondary="isSecondary"
      :field-key="fieldKey"
      :find-list-name="findListName"
      :add="addAll"
      :explain="explain"
    >
      <template #refusal="{ error }"><slot name="refusal" :error="error" /></template>
    </PlannedItemsAddition>
    <p role="status" :class="outcome ? 'text-sm wrap-anywhere' : 'sr-only'">{{ outcome }}</p>
    <p v-if="problem" role="alert" class="text-sm text-destructive">{{ problem }}</p>

    <WorkItemQueryControls
      v-model:expression="expression"
      v-model:sorts="sorts"
      :workspace-id="workspace.id"
      :place="{ projectId }"
      :problems="problems"
      has-fixed-condition
    />
    <WorkItemFilterUnreadable v-if="isUnreadable" @drop="expression = undefined" />
    <PagedList
      ref="pages"
      :name="name"
      :load="load"
      :empty="expression ? itemTexts.list.noMatch.active : empty"
      refresh-on-return
      @shown="items = $event"
      @failed="failure = $event"
    >
      <template v-if="problems" #failure><WorkItemQueryRefusal /></template>
      <template #summary="{ total }">
        <p v-if="expression && total > 0" role="status" class="text-sm text-muted-foreground">
          {{ itemTexts.list.total(total) }}
        </p>
      </template>
      <template #rows="{ items: rows }">
        <WorkItemCollection v-slot="{ item }" :items="rows">
          <div
            class="flex flex-wrap items-start justify-between gap-x-4 gap-y-2"
            @focusin="select(item.id)"
          >
            <WorkItemRow
              :item="item"
              :is-selected="item.id === selectedId"
              :catalog="catalog"
              :list-name="findListName(item)"
              class="min-w-0 flex-1 basis-60"
            />
            <RowAction
              v-if="isOpen && isEditable(item)"
              :label="messages.remove"
              :subject="nameWorkItem(item)"
              :run="() => handleRemoval(item)"
              :explain="explain"
            />
          </div>
        </WorkItemCollection>
      </template>
    </PagedList>
    <WorkItemFrame
      v-if="openKey && navigation.presentation"
      ref="openFrame"
      :workspace="workspace"
      :item-key="openKey"
      :presentation="navigation.presentation"
      :navigation="navigation"
      @changed="refresh"
    />
  </section>
</template>
