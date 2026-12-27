<script setup lang="ts">
import { ChevronRight } from "@lucide/vue";

import { treeMessages } from "~/messages/tree";

/**
 * One line of `<NavigationTree>`, which handles its keys. `isTabStop` says that Tab leads here. The button
 * before the name is for a mouse and a finger. What else a row offers goes beside its item, not into it.
 */
const props = defineProps<{ row: TreeRow; isTabStop: boolean }>();
const emit = defineEmits<{ toggle: [] }>();

/** Deeper levels are not indented further, so that a name keeps some room. */
const DEEPEST_INDENT = 8;

const messages = useMessages(treeMessages);

const indent = computed(() => `${(Math.min(props.row.level, DEEPEST_INDENT) - 1) * 0.75}rem`);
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
</script>

<template>
  <li
    role="none"
    class="flex items-center rounded-md hover:bg-accent has-aria-[current=page]:bg-accent"
    :style="{ paddingInlineStart: indent }"
  >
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

    <NuxtLink
      v-if="row.path"
      v-bind="itemAttributes"
      :to="row.path"
      class="flex touch-target min-w-0 flex-1 items-center gap-2 rounded-md px-1.5 py-1 font-medium aria-[current=page]:text-accent-foreground"
    >
      <component
        :is="row.icon"
        aria-hidden="true"
        class="size-4 shrink-0 text-muted-foreground in-aria-[current=page]:text-primary"
      />
      <span class="min-w-0 wrap-anywhere">{{ row.label }}</span>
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
  </li>
</template>
