<script setup lang="ts">
import { ArrowLeft, ArrowRight, ChevronDown, EyeOff } from "@lucide/vue";

import { workItemViewMessages } from "~/messages/workItemViews";

/**
 * The names of the columns of `<WorkItemGrid>`. That of a property opens a menu that moves or hides its
 * column, and can be dragged. Shift with an arrow key moves the column too.
 */
const props = defineProps<{
  /** The columns that are on the page. */
  columns: readonly GridColumn[];
  /** Every property that has a column, from left to right. */
  properties: readonly string[];
  sizes: GridSizes;
  /** The column that is a stop for Tab, only while this row is the active one. */
  activeColumn: string | undefined;
  draggedProperty: string | undefined;
  mark: { tabId: string; side: "before" | "after" } | undefined;
}>();
const emit = defineEmits<{
  move: [property: string, step: -1 | 1];
  hide: [property: string];
  press: [event: PointerEvent, property: string];
}>();

const messages = useMessages(workItemViewMessages);
const { nameProperty } = useWorkItemContext();

const row = useTemplateRef("row");
const isMenuOpen = ref(false);
/** What the menu is about and where it opens. It stays while the menu closes. */
const menu = shallowRef<{ property: string; button: Element }>();

const actions = computed((): TreeAction[] => {
  const property = menu.value?.property ?? "";
  const index = props.properties.indexOf(property);
  const { moveLeft, moveRight } = messages.value.grid;
  const all: (TreeAction & { isPossible: boolean })[] = [
    {
      id: "left",
      label: moveLeft,
      icon: ArrowLeft,
      group: "place",
      isPossible: index > 0,
      run: () => emit("move", property, -1),
    },
    {
      id: "right",
      label: moveRight,
      icon: ArrowRight,
      group: "place",
      isPossible: index < props.properties.length - 1,
      run: () => emit("move", property, 1),
    },
    {
      id: "hide",
      label: messages.value.properties.remove(nameProperty(property)),
      icon: EyeOff,
      group: "personal",
      isPossible: true,
      run: () => emit("hide", property),
    },
  ];
  return all.filter(({ isPossible }) => isPossible);
});

function findButton(property: string): HTMLElement | null | undefined {
  return row.value?.querySelector<HTMLElement>(`[data-column="${CSS.escape(property)}"] button`);
}

async function toggleMenu(property: string, { currentTarget }: MouseEvent): Promise<void> {
  if (!(currentTarget instanceof Element)) return;
  const isShown = isMenuOpen.value && menu.value?.property === property;
  menu.value = { property, button: currentTarget };
  // Reka UI misses an anchor that arrives together with the opening.
  await nextTick();
  isMenuOpen.value = !isShown;
}

/** The button can be another one after its column moved. */
function returnFocus(): void {
  if (menu.value) findButton(menu.value.property)?.focus();
}
</script>

<template>
  <div
    ref="row"
    role="row"
    aria-rowindex="1"
    :data-row="HEADER_ROW"
    class="relative flex border-b bg-background text-xs font-medium text-muted-foreground"
    :style="{ width: `${sizes.width}px`, height: `${sizes.header}px` }"
  >
    <div
      class="sticky left-0 z-10 flex border-r bg-background"
      :style="{ width: `${sizes.choice + sizes.title}px` }"
    >
      <span
        role="columnheader"
        aria-colindex="1"
        :data-column="CHOICE_COLUMN"
        :tabindex="activeColumn === CHOICE_COLUMN ? 0 : -1"
        class="shrink-0 outline-offset-[-2px]"
        :style="{ width: `${sizes.choice}px` }"
      >
        <span class="sr-only">{{ messages.rows.choice }}</span>
      </span>
      <span
        role="columnheader"
        aria-colindex="2"
        :data-column="TITLE_COLUMN"
        :tabindex="activeColumn === TITLE_COLUMN ? 0 : -1"
        class="flex min-w-0 flex-1 items-center outline-offset-[-2px]"
      >
        {{ messages.rows.item }}
      </span>
    </div>
    <div
      v-for="{ property, columnNumber, left, width } in columns"
      :key="property"
      role="columnheader"
      :aria-colindex="columnNumber"
      :data-column="property"
      :data-tab-id="property"
      :data-drop="mark?.tabId === property ? mark.side : undefined"
      class="absolute inset-y-0 flex border-r border-border-low select-none [-webkit-touch-callout:none] before:pointer-events-none before:absolute before:inset-y-0 before:z-10 before:hidden before:w-0.5 before:bg-primary data-[drop=after]:before:-right-px data-[drop=after]:before:block data-[drop=before]:before:-left-px data-[drop=before]:before:block"
      :class="{ 'opacity-50': draggedProperty === property }"
      :style="{ left: `${sizes.choice + sizes.title + left}px`, width: `${width}px` }"
      @pointerdown="emit('press', $event, property)"
    >
      <button
        type="button"
        class="flex touch-target min-w-0 flex-1 items-center gap-1 px-2 text-left outline-offset-[-2px] hover:bg-accent hover:text-foreground"
        aria-haspopup="menu"
        :aria-expanded="isMenuOpen && menu?.property === property"
        :tabindex="activeColumn === property ? 0 : -1"
        :title="nameProperty(property)"
        @click="toggleMenu(property, $event)"
      >
        <span class="min-w-0 flex-1 truncate">{{ nameProperty(property) }}</span>
        <ChevronDown class="size-3 shrink-0" aria-hidden="true" />
      </button>
    </div>
    <TreeMenu
      v-if="menu"
      :key="menu.property"
      v-model:open="isMenuOpen"
      :label="messages.grid.column(nameProperty(menu.property))"
      :actions="actions"
      :anchor="menu.button"
      @closed="returnFocus"
    />
  </div>
</template>
