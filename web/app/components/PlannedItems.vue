<script setup lang="ts">
import type { components } from "~/generated/api";
import { plannedItemMessages } from "~/messages/plannedItems";
import { workItemMessages } from "~/messages/workItems";
import type { WorkItemPlace, WorkItemQuery } from "~/utils/workItemLayouts";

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
const { entries: types, reload: reloadTypes } = useWorkItemTypes(props.workspace.id);
const { entries: priorities, reload: reloadPriorities } = useWorkItemPriorities(props.workspace.id);
useLiveWorkspace(props.workspace.id);
useLiveReload(props.workspace.id, () => Promise.all([reloadTypes(), reloadPriorities()]), {
  requests: 2,
});
const mayEditSome = useFieldEditing(props.workspace.id, props.projectId, props.fieldKey);
const titleId = useId();

const catalog = computed(() => {
  const choices = [...(types.value ?? []), ...(priorities.value ?? [])];
  return new Map(choices.map((entry) => [entry.id, entry]));
});

const { expression, isUnreadable, sorts } = useWorkItemQueryAddress();
const query = computed<WorkItemQuery>(() => ({
  projectId: props.projectId,
  filter: expression.value,
  sorts: [...sorts.value],
  timeZone: readDeviceTimeZone(),
}));
const problems = shallowRef<QueryProblems>();
const inPlan: WorkItemCondition = {
  field: props.fieldKey,
  operator: "is_any_of",
  operands: [{ text: props.planId }],
};

const frame = useTemplateRef("frame");
const pages = useTemplateRef("pages");
const addition = useTemplateRef("addition");
const openFrame = useTemplateRef("openFrame");
const items = shallowRef<readonly WorkItem[]>([]);

const places = computed(() =>
  items.value.map((item): WorkItemPlace => ({ key: toPlaceKey("", item.id), item })),
);

function findLink(placeKey: string): HTMLElement | null | undefined {
  return frame.value?.querySelector<HTMLElement>(
    `[data-place="${CSS.escape(placeKey)}"] [data-item-id]`,
  );
}

const { openKey, selectedKey, select, navigation } = useWorkItemBrowsing(
  props.workspace.id,
  places,
  {
    hasMoreAfter: (placeKey) =>
      Boolean(pages.value?.hasMore) && places.value.at(-1)?.key === placeKey,
    loadMoreAfter: async () => pages.value?.loadMore(),
    revealPlace: async (placeKey) => findLink(placeKey)?.scrollIntoView({ block: "nearest" }),
    focusPlace: async (placeKey) => ((placeKey && findLink(placeKey)) || frame.value)?.focus(),
  },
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
  pages.value?.forgetItems([item.id]);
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
    <PlannedItemPages
      ref="pages"
      v-slot="{ items: rows }"
      :workspace-id="workspace.id"
      :query="query"
      :fixed="inPlan"
      :empty="expression ? itemTexts.list.noMatch.active : empty"
      :is-total-shown="expression !== undefined"
      @shown="items = $event"
      @refused="problems = $event"
    >
      <ul class="divide-y border-y empty:hidden">
        <li
          v-for="item in rows"
          :key="item.id"
          :data-place="toPlaceKey('', item.id)"
          class="flex flex-wrap items-start justify-between gap-x-4 gap-y-2 py-2 hover:bg-accent"
          @focusin="select(toPlaceKey('', item.id))"
        >
          <WorkItemRow
            :item="item"
            :is-selected="selectedKey === toPlaceKey('', item.id)"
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
        </li>
      </ul>
    </PlannedItemPages>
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
