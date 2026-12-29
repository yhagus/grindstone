<script setup lang="ts">
import { commonMessages } from "~/messages/common";
import { treeMessages } from "~/messages/tree";

/**
 * The projects of the open workspace with their folders, lists and pages. Tab leads to one row and its buttons,
 * and the arrow keys, Home and End move between the rows. A right click, the menu key and a button open
 * the menu of a row. All but the projects can be dragged, and the menu moves them too.
 */
const common = useMessages(commonMessages);
const messages = useMessages(treeMessages);
const { describeApiError } = useApiErrorMessages();
const { tree, failure, reload } = useWorkspaceTree();
const { setExpanded } = useTreeBranches();
const { announce } = useTreeNotice();
const { moveAtOnce } = useTreeMoves();
const { listActions } = useTreeActions({ startRename });
const { isMenuOpen, menu, menuLabel, menuActions, openMenu, toggleMenu } = useTreeMenu(listActions);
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
  if (isExpanded !== undefined) setExpanded(id, !isExpanded);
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

/** The row whose name is edited in place. */
const renamedId = ref<string>();

function startRename(entryId: string): void {
  renamedId.value = entryId;
}

async function handleRenamed(row: TreeRow, name?: string): Promise<void> {
  const hadFocus = list.value?.contains(document.activeElement);
  renamedId.value = undefined;
  if (name !== undefined) announce(messages.value.rename.done(name));
  await nextTick();
  // The user may have gone elsewhere already.
  if (hadFocus && document.activeElement === document.body) focusRow(findRow(row.id));
}

function handleContextMenu(event: MouseEvent): void {
  // A finger that holds a row to drag it asks for the menu too.
  if (dragged.value) return event.preventDefault();
  const line = findLine(event.target);
  const row = findRow(line?.dataset.treeLine);
  // The field of a name has a menu of the browser.
  if (!line || !row?.hasMenu || row.id === renamedId.value) return;
  event.preventDefault();
  openMenu(row.id, "all", findMenuAnchor(event, line));
}

const { dragged, pointer, mark, startDrag, handleTouchMove } = useTreeDrag(
  list,
  rows,
  (nodeId, place) => {
    focusRow(findRow(nodeId));
    void moveAtOnce(nodeId, place);
  },
);

function handlePointerDown(event: PointerEvent): void {
  if (!(event.target instanceof Element)) return;
  const item = event.target.closest<HTMLElement>("[data-tree-row]");
  if (item?.dataset.treeRow) startDrag(event, item.dataset.treeRow);
}

/** The line of the tree that `target` is on. */
function findLine(target: EventTarget | null): HTMLElement | null {
  return target instanceof Element ? target.closest<HTMLElement>("[data-tree-line]") : null;
}

function handleKey(event: KeyboardEvent): void {
  if (isMenuPress(event)) {
    const row = findRow(findLine(event.target)?.dataset.treeLine);
    const element = row && findElement(row.id);
    if (!row?.hasMenu || !element) return;
    event.preventDefault();
    return openMenu(row.id, "all", element);
  }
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
  if (!findRow(renamedId.value)) renamedId.value = undefined;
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
      @contextmenu="handleContextMenu"
      @pointerdown="handlePointerDown"
      @touchmove="handleTouchMove"
    >
      <NavigationTreeRow
        v-for="row in rows"
        :key="row.id"
        :row="row"
        :is-tab-stop="row.id === tabStop?.id"
        :open-menu="isMenuOpen && row.id === menu?.entryId ? menu.kind : undefined"
        :is-dragged="row.id === dragged?.id"
        :drop-side="row.id === mark?.rowId ? mark.side : undefined"
        @toggle="handleToggle(row)"
        @open-menu="(kind, button) => toggleMenu(row.id, kind, button)"
      >
        <template v-if="tree && row.id === renamedId && row.entry?.isPathOnly === false" #default>
          <NavigationTreeRename
            :workspace-id="tree.workspaceId"
            :entry="row.entry"
            @done="handleRenamed(row, $event)"
          />
        </template>
      </NavigationTreeRow>
    </ul>
    <p v-else-if="tree" class="px-2 text-muted-foreground">{{ messages.navigation.empty }}</p>
    <div v-else-if="failure" class="space-y-2 px-2">
      <p role="alert" class="text-destructive">{{ describeApiError(failure) }}</p>
      <Button variant="outline" size="sm" class="touch-target" @click="reload">
        {{ common.tryAgain }}
      </Button>
    </div>
    <p v-else role="status" class="px-2 text-muted-foreground">{{ messages.navigation.loading }}</p>

    <TreeMenu
      v-model:open="isMenuOpen"
      :label="menuLabel"
      :actions="menuActions"
      :anchor="menu?.anchor"
      @closed="focusRow(findRow(menu?.entryId) ?? tabStop)"
    />
    <Teleport to="body">
      <div
        v-if="dragged"
        aria-hidden="true"
        class="pointer-events-none fixed top-3 left-3 z-60 flex max-w-60 items-center gap-2 rounded-2xl bg-popover px-2 py-1 text-sm font-medium text-popover-foreground shadow-menu"
        :style="{ translate: `${pointer.x}px ${pointer.y}px` }"
      >
        <component :is="findEntryIcon(dragged)" class="size-4 shrink-0 text-muted-foreground" />
        <span class="truncate">{{ dragged.name }}</span>
      </div>
    </Teleport>
  </div>
</template>
