<script setup lang="ts">
import { commonMessages } from "~/messages/common";
import { treeMessages } from "~/messages/tree";

/**
 * The projects of the open workspace with their folders and lists. It is one stop for Tab, and the arrow
 * keys, Home and End move in it. The way to the open page is unfolded when that opens or moves.
 */
const common = useMessages(commonMessages);
const messages = useMessages(treeMessages);
const { describeApiError } = useApiErrorMessages();
const { tree, failure, reload } = useWorkspaceTree();
const { setExpanded } = useTreeBranches();
const openEntry = useOpenTreeEntry();
const rows = useTreeRows();

const titleId = useId();
const list = useTemplateRef("list");

/** The row that had the focus last. */
const lastFocusedId = ref<string>();
const tabStop = computed(
  () =>
    findRow(lastFocusedId.value) ??
    findRow(openEntry.value?.id) ??
    findRow(openEntry.value?.projectId) ??
    rows.value[0],
);

function findRow(id: string | undefined): TreeRow | undefined {
  return rows.value.find((row) => row.id === id);
}

function findElement(id: string): HTMLElement | null | undefined {
  return list.value?.querySelector<HTMLElement>(`[data-tree-row="${CSS.escape(id)}"]`);
}

function focusRow(row: TreeRow | undefined): void {
  if (row) findElement(row.id)?.focus();
}

function toggle({ id, isExpanded }: TreeRow): void {
  if (isExpanded !== undefined) setExpanded([id], !isExpanded);
}

/** The keys go on from the row whose button was pressed. */
function handleToggle(row: TreeRow): void {
  toggle(row);
  focusRow(row);
}

function handleFocus({ target }: FocusEvent): void {
  if (target instanceof HTMLElement && target.dataset.treeRow) {
    lastFocusedId.value = target.dataset.treeRow;
  }
}

function handleKey(event: KeyboardEvent): void {
  if (event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return;
  // A button beside an item keeps its keys.
  if (!(event.target instanceof HTMLElement)) return;
  const { treeRow } = event.target.dataset;
  const index = rows.value.findIndex(({ id }) => id === treeRow);
  const row = rows.value[index];
  if (!row) return;

  const next = rows.value[index + 1];
  const actions: Partial<Record<string, () => void>> = {
    ArrowDown: () => focusRow(next),
    ArrowUp: () => focusRow(rows.value[index - 1]),
    Home: () => focusRow(rows.value[0]),
    End: () => focusRow(rows.value.at(-1)),
    // The first row in an open branch follows it.
    ArrowRight: () => (row.isExpanded ? focusRow(next) : toggle(row)),
    ArrowLeft: () => (row.isExpanded ? toggle(row) : focusRow(findRow(row.parentId))),
  };
  // The browser follows a link itself.
  if (!row.path) actions.Enter = () => toggle(row);

  const action = actions[event.key];
  if (!action) return;
  event.preventDefault();
  action();
}

/** The IDs of what has to be unfolded for the open page to be in sight. */
const openWay = computed(() =>
  openEntry.value ? tree.value?.ancestorsOf(openEntry.value.id).map(({ id }) => id) : undefined,
);
watch(
  // Another answer with the same way does not unfold what the user has folded since.
  () => openWay.value?.join(" "),
  () => {
    if (openWay.value) setExpanded(openWay.value, true);
  },
  { immediate: true },
);

watch(
  () => findRow(openEntry.value?.id)?.id,
  async (id) => {
    if (!id) return;
    await nextTick();
    findElement(id)?.scrollIntoView({ block: "nearest" });
  },
  { immediate: true },
);

watch(
  () => openEntry.value?.id,
  () => {
    lastFocusedId.value = undefined;
  },
);

// Runs before the page changes. The row with the focus may be gone afterwards.
watch(rows, async () => {
  if (!list.value?.contains(document.activeElement)) return;
  await nextTick();
  if (document.activeElement === document.body) focusRow(tabStop.value);
});
</script>

<template>
  <div class="space-y-1">
    <p :id="titleId" class="px-2 py-1 text-xs font-medium text-muted-foreground">
      {{ messages.navigation.title }}
    </p>
    <ul
      v-if="rows.length > 0"
      ref="list"
      role="tree"
      :aria-labelledby="titleId"
      class="space-y-0.5"
      @keydown="handleKey"
      @focusin="handleFocus"
    >
      <NavigationTreeRow
        v-for="row in rows"
        :key="row.id"
        :row="row"
        :is-tab-stop="row.id === tabStop?.id"
        @toggle="handleToggle(row)"
      />
    </ul>
    <p v-else-if="tree" class="px-2 text-muted-foreground">{{ messages.navigation.empty }}</p>
    <div v-else-if="failure" class="space-y-2 px-2">
      <p role="alert" class="text-destructive">{{ describeApiError(failure) }}</p>
      <Button variant="outline" size="sm" class="touch-target" @click="reload">
        {{ common.tryAgain }}
      </Button>
    </div>
    <p v-else role="status" class="px-2 text-muted-foreground">{{ messages.navigation.loading }}</p>
  </div>
</template>
