<script setup lang="ts">
import type { components } from "~/generated/api";
import { plannedItemMessages } from "~/messages/plannedItems";

/**
 * The work items of something with which a project plans, such as a cycle, from any of its lists. They open
 * over the page as in every list. Whoever may edit the field with `fieldKey` of a work item can add it and take
 * it out. Each of these changes the work item, not the plan.
 */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  projectId: string;
  planName: string;
  /** The key of the loaded data. */
  name: string;
  load: (page: number) => Promise<{
    items: WorkItem[];
    total: number;
    page: number;
    limit: number;
  }>;
  /** Stands in for the list when it is empty. */
  empty: string;
  fieldKey: WorkItemFieldKey;
  /** Whether the plan takes changes at all. */
  isOpen: boolean;
  /** Whether the plan has the work item already. */
  isIncluded: (item: WorkItem) => boolean;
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
const { tree } = useWorkspaceTree();
const { entries: types } = useWorkItemTypes(props.workspace.id);
const { entries: priorities } = useWorkItemPriorities(props.workspace.id);
const mayEditSome = useFieldEditing(props.workspace.id, props.projectId, props.fieldKey);
const titleId = useId();

const catalog = computed(() => {
  const choices = [...(types.value ?? []), ...(priorities.value ?? [])];
  return new Map(choices.map((entry) => [entry.id, entry]));
});

const frame = useTemplateRef("frame");
const pages = useTemplateRef("pages");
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
  await pages.value?.checkAgain();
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

async function addAll(itemIds: readonly string[]): Promise<void> {
  announce(undefined);
  await sendChange(itemIds, () => props.add(itemIds));
  announce(messages.value.add.added(itemIds.length));
}
</script>

<template>
  <section ref="frame" tabindex="-1" :aria-labelledby="titleId" class="space-y-4 outline-none">
    <h2 :id="titleId" class="text-xl font-semibold">{{ messages.title }}</h2>
    <PlannedItemsAddition
      :workspace-id="workspace.id"
      :project-id="projectId"
      :plan-name="planName"
      :can-add="isOpen && mayEditSome"
      :is-offered="(item) => isEditable(item) && !isIncluded(item)"
      :add="addAll"
      :explain="explain"
    >
      <template #refusal="{ error }"><slot name="refusal" :error="error" /></template>
    </PlannedItemsAddition>
    <p role="status" :class="outcome ? 'text-sm wrap-anywhere' : 'sr-only'">{{ outcome }}</p>
    <p v-if="problem" role="alert" class="text-sm text-destructive">{{ problem }}</p>

    <PagedList
      ref="pages"
      :name="name"
      :load="load"
      :empty="empty"
      refresh-on-return
      @shown="items = $event"
    >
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
