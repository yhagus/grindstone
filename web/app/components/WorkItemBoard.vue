<script setup lang="ts">
import { ArrowRight, ArrowRightLeft, Ban, Plus, X } from "@lucide/vue";
import { useVirtualizer } from "@tanstack/vue-virtual";
import { useEventListener } from "@vueuse/core";

import { workItemBoardMessages } from "~/messages/workItemBoard";

/**
 * The columns of a Board, below `<WorkItemGroups>`. Dragging a card, its menu and Shift with an arrow key give
 * the work item the value of another column. `useBoardMoves()` holds these moves. Of many columns, only those
 * near the part in sight are on the page.
 */
const props = defineProps<{
  workspaceId: string;
  place: QueryPlace;
  groups: readonly WorkItemGroup[];
  /** The field that groups the work items, once it is known. */
  field: QueryField | undefined;
  properties: readonly string[];
  sorts: readonly WorkItemSort[];
  isArchive: boolean;
  loadMore: (groupValue: string) => Promise<void>;
}>();
/** Something is out of date and has to be loaded again. */
const emit = defineEmits<{ outdated: [] }>();

const COLUMN_WIDTH = 264;
const COLUMN_GAP = 8;
/** A Board with no more columns than this has all of them on the page. */
const MOST_WHOLE = 20;
/** How many columns beside the part in sight are on the page of a larger one. */
const OVERSCAN = 2;

const messages = useMessages(workItemBoardMessages);
const { nameProperty } = useWorkItemContext();
const { tree } = useWorkspaceTree();
const { canCreate, openCreation } = useWorkItemCreation();
const id = useId();
const frame = useTemplateRef("frame");

const { columns, canMove, isMoving, move, refusal, dismissRefusal, heldMove, announcement } =
  useBoardMoves(props.workspaceId, {
    readGroups: () => props.groups,
    readField: () => props.field,
    reload: () => emit("outdated"),
  });

/** The card with the focus, and the one that the keyboard goes to. Both stay on the page. */
const focusedId = ref<string>();
const revealedPlace = shallowRef<{ column: string; itemId: string }>();
const { dragged, pointer, target, startDrag, handleTouchMove, handleContextMenu } = useCardDrag(
  frame,
  ({ itemId, from }, to) => void moveCard(itemId, from, to),
);
const draggedItem = computed(() =>
  dragged.value ? findItem(dragged.value.itemId, dragged.value.from) : undefined,
);
/** Where the card on its way would go now. */
const targetColumn = computed(() =>
  target.value === dragged.value?.from
    ? undefined
    : columns.value.find(({ value }) => value === target.value),
);
const keptIds = computed(() =>
  [focusedId.value, revealedPlace.value?.itemId, dragged.value?.itemId].flatMap(
    (itemId) => itemId ?? [],
  ),
);

/** The column in which the user enters a title, and the title, which stays when they go to another one. */
const creationColumn = ref<string>();
const newTitle = ref("");

const columnWindow = useVirtualizer<HTMLElement, HTMLElement>(
  computed(() => {
    const { value: all } = columns;
    const kept = [revealedPlace.value?.column, dragged.value?.from, creationColumn.value];
    const keptIndexes = all.flatMap(({ value, items }, index) =>
      kept.includes(value) || items?.some((item) => item.id === focusedId.value) ? index : [],
    );
    return {
      horizontal: true,
      count: all.length,
      getScrollElement: () => frame.value,
      getItemKey: (index: number) => all[index]?.value ?? index,
      estimateSize: () => COLUMN_WIDTH,
      gap: COLUMN_GAP,
      overscan: all.length <= MOST_WHOLE ? MOST_WHOLE : OVERSCAN,
      initialRect: { width: COLUMN_WIDTH, height: 0 },
      rangeExtractor: (range: ShownRange) => listShownIndexes(range, keptIndexes),
    };
  }),
);
/** The columns on the page. `room` is the width of those before it that are not. */
const shownColumns = computed(() => {
  let end = 0;
  return columnWindow.value.getVirtualItems().flatMap(({ index, start, size }) => {
    const column = columns.value[index];
    if (!column) return [];
    const room = start - end;
    end = start + size;
    return { column, room };
  });
});

function findItem(itemId: string, column: string): WorkItem | undefined {
  const { items } = columns.value.find(({ value }) => value === column) ?? {};
  return items?.find((item) => item.id === itemId);
}

const isMovable = computed(
  () => props.field !== undefined && columns.value.some(({ value }) => canHoldCards(value)),
);
function canHoldCards(value: string): boolean {
  return props.field !== undefined && toColumnValues(props.field, value) !== undefined;
}

function listTargets(item: WorkItem, from: string): readonly WorkItemGroup[] {
  return columns.value.filter(({ value }) => value !== from && canMove(item, from, value));
}

const order = computed(() => {
  if (props.sorts.length === 0) return messages.value.newestFirst;
  const { ascending, descending } = messages.value;
  const fields = props.sorts.map(({ field, descending: isDescending }) =>
    (isDescending ? descending : ascending)(nameProperty(field)),
  );
  return messages.value.sortedBy(fields.join("; "));
});

/** What the column says about the card on its way. */
function describeDrop(value: string): "from" | "open" | "closed" | undefined {
  if (!dragged.value || !draggedItem.value) return undefined;
  const { from } = dragged.value;
  if (value === from) return "from";
  return canMove(draggedItem.value, from, value) ? "open" : "closed";
}

function findCard(itemId: string, column?: string): HTMLElement | undefined {
  const cards = [...(frame.value?.querySelectorAll<HTMLElement>("[data-place]") ?? [])];
  const own = cards.filter(({ dataset }) => dataset.place?.endsWith(`/${itemId}`));
  return own.find(({ dataset }) => dataset.place === toPlaceKey(column ?? "", itemId)) ?? own[0];
}

/** Brings the card on the page and in sight. */
async function reveal(itemId: string, column: string): Promise<void> {
  revealedPlace.value = { itemId, column };
  await nextTick();
  await nextTick();
  findCard(itemId, column)?.scrollIntoView({
    block: "nearest",
    inline: "nearest",
    behavior: "instant",
  });
}

async function focusCard(itemId: string, column: string): Promise<void> {
  await reveal(itemId, column);
  // The editor that completes a move has the focus, and would close without it.
  if (heldMove.value) return;
  const link = findCard(itemId, column)?.querySelector<HTMLElement>("[data-item-id]");
  link?.focus({ preventScroll: true });
}

async function moveCard(itemId: string, from: string, to: string): Promise<void> {
  const ending = move(itemId, from, to);
  const column = columns.value.find(({ items }) => items?.some((item) => item.id === itemId));
  if (column) await focusCard(itemId, column.value);
  await ending;
}

async function closeRefusal(itemId: string, column: string): Promise<void> {
  dismissRefusal();
  await focusCard(itemId, column);
}

function moveBeside(event: KeyboardEvent, item: WorkItem, from: string): void {
  if (event.ctrlKey || event.altKey || event.metaKey || !isMovable.value) return;
  event.preventDefault();
  const step = event.key === "ArrowRight" ? 1 : -1;
  const index = columns.value.findIndex(({ value }) => value === from);
  const beside = columns.value[index + step];
  if (beside) void moveCard(item.id, from, beside.value);
}

useEventListener(frame, "focusin", ({ target: focused }) => {
  const card = focused instanceof Element ? focused.closest("[data-place]") : undefined;
  focusedId.value = card?.querySelector<HTMLElement>("[data-item-id]")?.dataset.itemId;
});

// A card that gets another place is another element there, or loses the focus on its way.
watch(columns, async (_, before) => {
  const { activeElement } = document;
  const card = frame.value?.contains(activeElement) && activeElement?.closest("[data-place]");
  const itemId = card && card.querySelector<HTMLElement>("[data-item-id]")?.dataset.itemId;
  if (!itemId) return;
  await nextTick();
  if (document.activeElement !== document.body) return;
  const isIn = ({ items }: WorkItemGroup): boolean =>
    items?.some((item) => item.id === itemId) ?? false;
  const column = columns.value.find(isIn);
  if (column) return focusCard(itemId, column.value);
  // It is further down in the column than what is loaded.
  const last = before.find(isIn);
  frame.value
    ?.querySelector<HTMLElement>(`[data-column="${CSS.escape(last?.value ?? "")}"]`)
    ?.focus({ preventScroll: true });
});

const menu = shallowRef<{ item: WorkItem; from: string; button: HTMLElement }>();
const isMenuOpen = ref(false);
const menuActions = computed((): TreeAction[] => {
  if (!menu.value) return [];
  const { item, from } = menu.value;
  return listTargets(item, from).map(({ value, name }) => ({
    id: value,
    label: name,
    icon: ArrowRight,
    group: "place",
    run: () => moveCard(item.id, from, value),
  }));
});
function openMenu(event: MouseEvent, item: WorkItem, from: string): void {
  if (!(event.currentTarget instanceof HTMLElement)) return;
  isMenuOpen.value = !(isMenuOpen.value && menu.value?.item.id === item.id);
  menu.value = { item, from, button: event.currentTarget };
}

/** The card beside which the user completes a move. */
const heldCard = shallowRef<HTMLElement>();
watch(heldMove, async (held) => {
  await nextTick();
  heldCard.value = held && findCard(held.item.id);
});
async function endHeldMove(isLeft: boolean): Promise<void> {
  const itemId = heldMove.value?.item.id;
  heldMove.value = undefined;
  const column = columns.value.find(({ items }) => items?.some((item) => item.id === itemId));
  if (itemId && column && !isLeft) await focusCard(itemId, column.value);
}
const { leaveOutItem } = useWorkItemContext();
async function handleGone(): Promise<void> {
  const itemId = heldMove.value?.item.id;
  heldMove.value = undefined;
  if (itemId) await leaveOutItem(itemId);
}

/** The list of the page, when the user may create work items there. */
const creationList = computed(() => {
  const list = props.place.listId ? tree.value?.find(props.place.listId) : undefined;
  if (props.isArchive || !tree.value || !list || !isReachedNode(list)) return undefined;
  return isPermitted(tree.value, list, "work_item.create") ? list : undefined;
});
/** On a page with several lists, the form asks for one. */
const createsInForm = computed(
  () => !props.place.listId && !props.isArchive && canCreate.value && isMovable.value,
);
function canStartIn({ value, status }: WorkItemGroup): boolean {
  return canHoldCards(value) && (!status || status.effect === "not_started");
}
function createInForm(value: string): void {
  const values = props.field && toColumnValues(props.field, value);
  openCreation({ values });
}
function openTitle(value: string, isOpen: boolean): void {
  creationColumn.value = isOpen ? value : undefined;
}

function columnTone({ status, color }: WorkItemGroup) {
  if (!color || status?.effect === "not_started")
    return { "--status": "var(--muted-foreground)", "--tint": "10%" };
  // A pale or very dark custom fill cannot also serve as text on its tint.
  const luminance = colorLuminance(color);
  const lightCount = luminance <= 0.15 ? color : "var(--foreground)";
  const darkCount = luminance >= 0.28 ? color : "var(--foreground)";
  const yellow = color === STATUS_COLORS.yellow;
  return {
    "--status": color,
    "--tint": yellow ? "15%" : "5%",
    "--count": yellow
      ? "var(--warning-text)"
      : color === STATUS_COLORS.green
        ? "var(--success-text)"
        : `light-dark(${lightCount}, ${darkCount})`,
  };
}

defineExpose({
  async reveal(placeKey: string) {
    const end = placeKey.lastIndexOf("/");
    await reveal(placeKey.slice(end + 1), placeKey.slice(0, end));
  },
});
</script>

<template>
  <div class="space-y-2">
    <p class="text-xs text-muted-foreground">
      {{ order }} {{ isMovable ? messages.movable : messages.unmovable }}
    </p>
    <p role="status" class="sr-only">{{ announcement }}</p>
    <!-- Without `relative`, text for screen readers in the columns would widen the page itself. -->
    <div
      ref="frame"
      class="relative flex overflow-x-auto overscroll-x-contain pb-3"
      :class="dragged ? 'items-stretch' : 'items-start'"
      @touchmove="handleTouchMove"
      @contextmenu="handleContextMenu"
      @dragstart.prevent
    >
      <section
        v-for="{ column, room } in shownColumns"
        :key="column.value"
        :data-column="column.value"
        :data-drop="describeDrop(column.value)"
        :data-over="target === column.value || undefined"
        :aria-labelledby="`${id}-${column.value}`"
        tabindex="-1"
        :style="[columnTone(column), { marginLeft: `${room}px` }]"
        class="flex max-h-[max(20rem,calc(100dvh-var(--bar-height)-10rem))] w-[264px] shrink-0 flex-col rounded-t-2xl rounded-b-lg bg-[color-mix(in_srgb,var(--status)_var(--tint),var(--background))] -outline-offset-2 outline-primary data-[drop=closed]:opacity-60 data-[drop=closed]:data-over:outline-2 data-[drop=closed]:data-over:outline-destructive data-[drop=closed]:data-over:outline-dashed data-[drop=open]:data-over:outline-2"
      >
        <h3 class="flex min-h-10 shrink-0 items-center gap-2 p-2 text-xs font-medium">
          <WorkItemGroupName :id="`${id}-${column.value}`" :group="column" />
          <WorkItemGroupCount :count="column.count" />
          <span
            v-if="describeDrop(column.value) === 'closed'"
            class="ml-auto inline-flex shrink-0 items-center gap-1 text-foreground"
          >
            <Ban class="size-4" aria-hidden="true" />{{ messages.notAllowed }}
          </span>
        </h3>
        <WorkItemBoardCards
          v-slot="{ item, placeKey }"
          :group="column"
          :kept-ids="keptIds"
          :load-more="loadMore"
          class="min-h-10 rounded-xl bg-card p-3 shadow-rest transition-shadow hover:shadow-raised has-aria-[current=true]:ring-1 has-aria-[current=true]:ring-primary"
          @added="focusCard($event, column.value)"
        >
          <div
            :aria-busy="isMoving(item.id) || undefined"
            class="group/card -m-3 p-3 aria-busy:opacity-70"
            :class="{
              'opacity-40': dragged?.itemId === item.id,
              'cursor-grab select-none [-webkit-touch-callout:none]':
                listTargets(item, column.value).length > 0,
            }"
            @pointerdown="
              listTargets(item, column.value).length > 0 &&
              startDrag($event, { itemId: item.id, from: column.value })
            "
            @keydown.shift.left="moveBeside($event, item, column.value)"
            @keydown.shift.right="moveBeside($event, item, column.value)"
          >
            <WorkItemEntry
              :item="item"
              :place-key="placeKey"
              :properties="properties"
              class="relative"
            >
              <Button
                v-if="listTargets(item, column.value).length > 0"
                type="button"
                variant="ghost"
                size="icon-sm"
                class="absolute -top-2 -right-2 touch-target group-focus-within/card:opacity-100 group-hover/card:opacity-100 aria-expanded:opacity-100 pointer-fine:opacity-0"
                aria-haspopup="menu"
                :aria-expanded="isMenuOpen && menu?.item.id === item.id"
                :aria-label="messages.move(item.key)"
                :title="messages.move(item.key)"
                @click="openMenu($event, item, column.value)"
              >
                <ArrowRightLeft aria-hidden="true" />
              </Button>
            </WorkItemEntry>
            <div
              v-if="refusal?.itemId === item.id"
              role="alert"
              class="mt-2 flex items-start gap-1 rounded-md bg-destructive/10 p-2 text-xs text-destructive"
            >
              <p class="min-w-0 flex-1 wrap-anywhere">{{ refusal.text }}</p>
              <Button
                type="button"
                variant="ghost"
                size="icon-sm"
                class="-m-1 touch-target shrink-0"
                :aria-label="messages.dismiss"
                @click="closeRefusal(item.id, column.value)"
              >
                <X aria-hidden="true" />
              </Button>
            </div>
          </div>
        </WorkItemBoardCards>
        <template v-if="canStartIn(column) && field">
          <WorkItemBoardCreation
            v-if="creationList"
            v-model:title="newTitle"
            :open="creationColumn === column.value"
            :workspace-id="workspaceId"
            :list="creationList"
            :column-name="column.name"
            :values="toColumnValues(field, column.value) ?? {}"
            @update:open="openTitle(column.value, $event)"
          />
          <div v-else-if="createsInForm" class="px-2 pb-2">
            <Button
              type="button"
              variant="ghost"
              size="sm"
              class="touch-target w-full justify-start"
              aria-haspopup="dialog"
              :aria-label="messages.createIn(column.name)"
              @click="createInForm(column.value)"
            >
              <Plus aria-hidden="true" />{{ messages.create }}
            </Button>
          </div>
        </template>
      </section>
      <div
        v-if="columns.length > shownColumns.length"
        aria-hidden="true"
        class="h-px shrink-0"
        :style="{
          width: `${columnWindow.getTotalSize() - (columnWindow.getVirtualItems().at(-1)?.end ?? 0)}px`,
        }"
      />
    </div>
    <TreeMenu
      v-if="menu"
      v-model:open="isMenuOpen"
      :label="messages.move(menu.item.key)"
      :actions="menuActions"
      :anchor="menu.button"
      @closed="menu.button.focus()"
    />
    <WorkItemCellEditor
      v-if="heldMove && heldCard"
      :item="findItem(heldMove.item.id, heldMove.item.statusId) ?? heldMove.item"
      property="status"
      :name="nameProperty('status')"
      :anchor="heldCard"
      :attempt="heldMove"
      @closed="endHeldMove"
      @gone="handleGone"
    />
    <div
      v-if="draggedItem"
      aria-hidden="true"
      class="pointer-events-none fixed z-50 w-60 -rotate-2 rounded-xl bg-card p-3 text-sm shadow-menu"
      :style="{ left: `${pointer.x + 8}px`, top: `${pointer.y + 8}px` }"
    >
      <span class="text-xs text-muted-foreground">{{ draggedItem.key }}</span>
      <span class="line-clamp-2 leading-5 font-medium wrap-anywhere">{{ draggedItem.title }}</span>
      <!-- The headings of the columns can be out of sight. -->
      <span v-if="targetColumn" class="mt-1 flex items-center gap-1 text-xs text-muted-foreground">
        <component
          :is="describeDrop(targetColumn.value) === 'closed' ? Ban : ArrowRight"
          class="size-4 shrink-0"
        />
        <span class="min-w-0 truncate">{{ targetColumn.name }}</span>
        <template v-if="describeDrop(targetColumn.value) === 'closed'">
          ({{ messages.notAllowed }})
        </template>
      </span>
    </div>
  </div>
</template>
