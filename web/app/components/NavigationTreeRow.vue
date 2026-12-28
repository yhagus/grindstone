<script setup lang="ts">
import { ChevronRight, Ellipsis, Plus } from "@lucide/vue";

import { treeMessages } from "~/messages/tree";

/**
 * One line of `<NavigationTree>`, which handles its keys, its menu and dragging. `isTabStop` says that Tab
 * leads here, and then on to the buttons after the name. The button before the name is for a mouse and a
 * finger. What else a row offers goes beside its item, not into it. The slot takes the place of the item
 * while its name is edited.
 */
const props = defineProps<{
  row: TreeRow;
  isTabStop: boolean;
  /** The buttons whose menu is open. */
  openMenu?: TreeMenuKind;
  isDragged: boolean;
  /** Where a dragged row would go in relation to this one. */
  dropSide?: DropSide;
}>();
const emit = defineEmits<{ toggle: []; openMenu: [kind: TreeMenuKind, button: Element] }>();
const slots = defineSlots<{ default?(): unknown }>();

/** Deeper levels are not indented further, so that a name keeps some room. */
const DEEPEST_INDENT = 8;

const messages = useMessages(treeMessages);

const indent = computed(() => `${(Math.min(props.row.level, DEEPEST_INDENT) - 1) * 18}px`);
const itemAttributes = computed(() => {
  const { id, level, position, siblingCount, isExpanded, path } = props.row;
  return {
    role: "treeitem",
    tabindex: props.isTabStop ? 0 : -1,
    "data-tree-row": id,
    "aria-level": level,
    "aria-posinset": position,
    "aria-setsize": siblingCount,
    "aria-expanded": isExpanded,
    // Nothing happens there: no page opens and no branch unfolds.
    "aria-disabled": !path && isExpanded === undefined ? true : undefined,
  };
});

const buttons = computed(() => {
  const { label, hasMenu, canCreate } = props.row;
  const { createIn, more } = messages.value.actions;
  const all: { kind: TreeMenuKind; icon: typeof Plus; label: string; isOffered: boolean }[] = [
    { kind: "create", icon: Plus, label: createIn(label), isOffered: canCreate },
    { kind: "all", icon: Ellipsis, label: more(label), isOffered: hasMenu },
  ];
  return all.filter(({ isOffered }) => isOffered);
});

function handleMenuButton(kind: TreeMenuKind, { currentTarget }: MouseEvent): void {
  if (currentTarget instanceof Element) emit("openMenu", kind, currentTarget);
}
</script>

<template>
  <li
    role="none"
    :data-tree-line="row.id"
    :data-drop="dropSide"
    class="group/row relative flex min-h-7 items-center rounded-md select-none [-webkit-touch-callout:none] before:pointer-events-none before:absolute before:inset-x-0 before:z-10 before:hidden before:h-0.5 before:bg-primary hover:bg-accent has-aria-[current=page]:bg-secondary data-[drop=after]:before:-bottom-0.5 data-[drop=after]:before:block data-[drop=before]:before:-top-0.5 data-[drop=before]:before:block data-[drop=into]:bg-accent data-[drop=into]:outline-2 data-[drop=into]:-outline-offset-2 data-[drop=into]:outline-primary"
    :class="{ 'opacity-50': isDragged }"
    :style="{ paddingInlineStart: `min(${indent}, 32%)` }"
  >
    <span
      v-if="row.level > 1"
      aria-hidden="true"
      class="absolute inset-y-0 border-l"
      :style="{ insetInlineStart: `calc(min(${indent}, 32%) - 9px)` }"
    />
    <button
      v-if="row.isExpanded !== undefined"
      type="button"
      tabindex="-1"
      class="grid size-6 touch-target shrink-0 place-items-center rounded-md text-muted-foreground hover:text-foreground"
      :aria-label="
        row.isExpanded
          ? messages.navigation.collapse(row.label)
          : messages.navigation.expand(row.label)
      "
      @click="emit('toggle')"
    >
      <ChevronRight
        aria-hidden="true"
        class="size-3.5 transition-transform"
        :class="{ 'rotate-90': row.isExpanded }"
      />
    </button>
    <span v-else aria-hidden="true" class="w-6 shrink-0" />

    <slot v-if="slots.default" />
    <template v-else>
      <NuxtLink
        v-if="row.path"
        v-bind="itemAttributes"
        :to="row.path"
        draggable="false"
        class="flex touch-target min-w-0 flex-1 items-center gap-2 rounded-md px-1.5 py-1 text-muted-foreground aria-[current=page]:text-accent-foreground"
      >
        <component
          :is="row.icon"
          aria-hidden="true"
          class="size-4 shrink-0 text-muted-foreground in-aria-[current=page]:text-primary"
        />
        <span class="min-w-0 wrap-anywhere">{{ row.label }}</span>
        <RestrictedMark v-if="row.entry" :entry="row.entry" class="size-3.5" />
      </NuxtLink>
      <span
        v-else
        v-bind="itemAttributes"
        class="flex touch-target min-w-0 flex-1 cursor-default items-center gap-2 rounded-md px-1.5 py-1 text-muted-foreground"
        @click="emit('toggle')"
      >
        <component :is="row.icon" v-if="row.icon" aria-hidden="true" class="size-4 shrink-0" />
        <span class="min-w-0 wrap-anywhere">{{ row.label }}</span>
      </span>

      <!-- Hidden only until a mouse or the focus is on the row, and never where a finger may be used too.
           A finger has no room for two, and the menu holds what the first one offers. -->
      <button
        v-for="{ kind, icon, label } in buttons"
        :key="kind"
        type="button"
        :tabindex="isTabStop ? 0 : -1"
        aria-haspopup="menu"
        :aria-expanded="openMenu === kind"
        :aria-label="label"
        :data-kind="kind"
        class="grid size-6 touch-target shrink-0 place-items-center rounded-md text-muted-foreground hover:text-foreground max-md:data-[kind=create]:hidden md:pointer-fine:not-any-pointer-coarse:not-group-focus-within/row:not-group-hover/row:not-aria-expanded:opacity-0 any-pointer-coarse:data-[kind=create]:hidden"
        @click="handleMenuButton(kind, $event)"
      >
        <component :is="icon" aria-hidden="true" class="size-4" />
      </button>
    </template>
  </li>
</template>
