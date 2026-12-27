<script setup lang="ts">
import {
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuPortal,
  DropdownMenuRoot,
  DropdownMenuSeparator,
} from "reka-ui";

/**
 * The menu with what the user can do with an entry of the tree. `label` names it. It opens beside
 * `anchor`, which is an element or a point on the screen. Give the focus back on `closed`: the chosen
 * action runs right after that, so that a dialog finds the way back too.
 */
const props = defineProps<{ label: string; actions: TreeAction[]; anchor?: MenuAnchor }>();
const emit = defineEmits<{ closed: [] }>();
const isOpen = defineModel<boolean>("open", { required: true });

let chosenAction: TreeAction | undefined;

/** The actions with a line before each group but the first. */
const items = computed(() =>
  props.actions.map((action, index) => ({
    ...action,
    startsGroup: index > 0 && props.actions[index - 1]?.group !== action.group,
  })),
);

/** The button that opened the menu closes it itself. */
function handleInteractOutside(event: Event): void {
  const { anchor } = props;
  if (!(anchor instanceof Element) || !(event.target instanceof Node)) return;
  if (anchor.contains(event.target)) event.preventDefault();
}

async function handleCloseFocus(event: Event): Promise<void> {
  event.preventDefault();
  const action = chosenAction;
  chosenAction = undefined;
  emit("closed");
  await nextTick();
  await action?.run();
}
</script>

<template>
  <DropdownMenuRoot v-model:open="isOpen" :modal="false">
    <DropdownMenuPortal>
      <!-- Without a trigger of its own, the menu has nothing that could label it. -->
      <DropdownMenuContent
        :reference="anchor"
        :aria-label="label"
        :aria-labelledby="undefined"
        align="start"
        :side-offset="4"
        :collision-padding="8"
        loop
        class="z-50 max-h-(--reka-dropdown-menu-content-available-height) max-w-[calc(100vw-1rem)] min-w-52 overflow-y-auto rounded-md border bg-popover p-1 text-sm text-popover-foreground shadow-md outline-none"
        @interact-outside="handleInteractOutside"
        @close-auto-focus="handleCloseFocus"
      >
        <template v-for="action in items" :key="action.id">
          <DropdownMenuSeparator v-if="action.startsGroup" class="-mx-1 my-1 h-px bg-border" />
          <DropdownMenuItem
            class="flex touch-target cursor-pointer items-center gap-2.5 rounded-md px-2 py-1.5 outline-none data-highlighted:bg-accent data-highlighted:text-accent-foreground"
            @select="chosenAction = action"
          >
            <component
              :is="action.icon"
              aria-hidden="true"
              class="size-4 shrink-0 text-muted-foreground"
            />
            {{ action.label }}
          </DropdownMenuItem>
        </template>
      </DropdownMenuContent>
    </DropdownMenuPortal>
  </DropdownMenuRoot>
</template>
