<script setup lang="ts">
import { Pencil } from "@lucide/vue";

import { workItemMoveMessages } from "~/messages/workItemMoves";
import { workItemMessages } from "~/messages/workItems";
import { workItemViewMessages } from "~/messages/workItemViews";

/**
 * A work item as a row of `<WorkItemGrid>`. The box that chooses it, the key and the title stay in sight, and
 * the link opens it over the page. Enter opens the editor of a cell, and F2 or the button in it that of the title.
 */
const props = defineProps<{
  item: WorkItem;
  placeKey: string;
  /** The columns that are on the page. */
  columns: readonly GridColumn[];
  sizes: GridSizes;
  /** The column that is a stop for Tab, only in the active row. */
  activeColumn: string | undefined;
}>();

const route = useRoute();
const messages = useMessages(workItemMessages);
const moveTexts = useMessages(workItemMoveMessages);
const viewTexts = useMessages(workItemViewMessages);
const { formatDate } = useDates();
const {
  isSelected,
  select,
  canChoose,
  isChosen,
  isFull,
  setChosen,
  nameProperty,
  canEditProperty,
  leaveOutItem,
} = useWorkItemContext();

const titleCell = useTemplateRef("titleCell");
const isTitleOpen = ref(false);

const isCurrent = computed(() => isSelected(props.placeKey));
const canEditTitle = computed(() => canEditProperty(props.item, TITLE_COLUMN));
const isChosenNow = computed(() => isChosen(props.item.id));
const canToggle = computed(() => canChoose(props.item) && (isChosenNow.value || !isFull.value));
/** A cell that stays in sight covers the others, so it needs a color of its own below that of the row. */
const frozenClass = computed(() =>
  isCurrent.value || isChosenNow.value
    ? "bg-background bg-[image:linear-gradient(var(--secondary),var(--secondary))]"
    : "bg-background group-hover/row:bg-[image:linear-gradient(var(--accent),var(--accent))]",
);

function toTabIndex(column: string): 0 | -1 {
  return props.activeColumn === column ? 0 : -1;
}

function openEditor(event: KeyboardEvent, column: string): void {
  if (column === TITLE_COLUMN) isTitleOpen.value = canEditTitle.value;
  else if (event.currentTarget instanceof HTMLElement) {
    event.currentTarget.querySelector("button")?.click();
  }
}

async function closeTitle(isLeft: boolean): Promise<void> {
  isTitleOpen.value = false;
  if (isLeft) return;
  await nextTick();
  titleCell.value?.querySelector("a")?.focus();
}

async function leaveOut(): Promise<void> {
  isTitleOpen.value = false;
  await leaveOutItem(props.item.id);
}
</script>

<template>
  <div
    role="row"
    :data-row="placeKey"
    :data-place="placeKey"
    :aria-selected="canChoose(item) ? isChosenNow : undefined"
    class="group/row absolute left-0 flex border-b text-xs"
    :class="isCurrent || isChosenNow ? 'bg-secondary' : 'hover:bg-accent'"
    :style="{ width: `${sizes.width}px`, height: `${sizes.row}px` }"
    @focusin="select(placeKey)"
  >
    <div
      class="sticky left-0 z-10 flex border-r"
      :class="frozenClass"
      :style="{ width: `${sizes.choice + sizes.title}px` }"
    >
      <div
        role="gridcell"
        aria-colindex="1"
        :data-column="CHOICE_COLUMN"
        :tabindex="canToggle ? undefined : toTabIndex(CHOICE_COLUMN)"
        class="grid shrink-0 place-items-center"
        :style="{ width: `${sizes.choice}px` }"
      >
        <Label v-if="canChoose(item)" class="size-full touch-target justify-center">
          <Checkbox
            :model-value="isChosenNow"
            :disabled="!canToggle"
            :tabindex="toTabIndex(CHOICE_COLUMN)"
            @update:model-value="setChosen([item], $event)"
          />
          <span class="sr-only">{{ moveTexts.selection.choose(nameWorkItem(item)) }}</span>
        </Label>
      </div>
      <div
        ref="titleCell"
        role="rowheader"
        aria-colindex="2"
        :data-column="TITLE_COLUMN"
        class="flex min-w-0 flex-1 items-center gap-x-2 pr-2 max-md:flex-col max-md:items-stretch max-md:justify-center pointer-coarse:flex-col pointer-coarse:items-stretch pointer-coarse:justify-center"
        :class="{ 'max-md:pr-12 pointer-coarse:pr-12': canEditTitle }"
        @keydown.f2.prevent="openEditor($event, TITLE_COLUMN)"
      >
        <!-- With a finger, the whole cell opens the work item. -->
        <span class="shrink-0 text-muted-foreground tabular-nums">
          {{ item.key }}
          <span v-if="item.archivedAt">
            {{ messages.list.archived(formatDate(item.archivedAt)) }}
          </span>
        </span>
        <NuxtLink
          :data-item-id="item.id"
          :to="toOpenWorkItem(route.query, item.key)"
          :replace="Boolean(route.query.item)"
          :aria-current="isCurrent || undefined"
          :tabindex="toTabIndex(TITLE_COLUMN)"
          :title="item.title"
          class="block min-w-0 truncate rounded-sm text-sm font-medium underline-offset-4 hover:underline max-md:after:absolute max-md:after:inset-y-0 max-md:after:right-0 max-md:after:left-11 pointer-coarse:after:absolute pointer-coarse:after:inset-y-0 pointer-coarse:after:right-0 pointer-coarse:after:left-11"
        >
          {{ item.title }}
        </NuxtLink>
        <!-- With the keyboard, F2 does the same from the link, which is the stop in this cell. -->
        <Button
          v-if="canEditTitle"
          type="button"
          variant="ghost"
          size="icon-sm"
          tabindex="-1"
          class="ml-auto touch-target shrink-0 text-muted-foreground group-hover/row:opacity-100 aria-expanded:opacity-100 max-md:absolute max-md:right-0.5 max-md:z-10 pointer-coarse:absolute pointer-coarse:right-0.5 pointer-coarse:z-10 md:pointer-fine:opacity-0"
          aria-haspopup="dialog"
          :aria-expanded="isTitleOpen"
          :aria-label="viewTexts.grid.editTitle(item.key)"
          :title="viewTexts.grid.editTitle(item.key)"
          @click="isTitleOpen = true"
        >
          <Pencil aria-hidden="true" />
        </Button>
        <WorkItemCellEditor
          v-if="isTitleOpen"
          :item="item"
          :property="TITLE_COLUMN"
          :name="nameProperty(TITLE_COLUMN)"
          :anchor="titleCell"
          @closed="closeTitle"
          @gone="leaveOut"
        />
      </div>
    </div>
    <div
      v-for="{ property, columnNumber, left, width } in columns"
      :key="property"
      role="gridcell"
      :aria-colindex="columnNumber"
      :aria-readonly="!canEditProperty(item, property)"
      :data-column="property"
      :tabindex="canEditProperty(item, property) ? undefined : toTabIndex(property)"
      class="absolute inset-y-0 flex items-center border-r border-border-low px-2 outline-offset-[-2px]"
      :style="{ left: `${sizes.choice + sizes.title + left}px`, width: `${width}px` }"
      @keydown.f2.prevent="openEditor($event, property)"
    >
      <WorkItemCell
        class="w-full"
        :item="item"
        :property="property"
        :is-tab-stop="activeColumn === property"
        is-single-line
      />
    </div>
  </div>
</template>
