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
 * action runs right after that, so that a dialog finds the way back too. A press elsewhere closes the menu
 * without that event, because the focus goes where the user pressed.
 */
const props = defineProps<{ label: string; actions: TreeAction[]; anchor?: MenuAnchor }>();
const emit = defineEmits<{ closed: [] }>();
const isOpen = defineModel<boolean>("open", { required: true });

let chosenAction: TreeAction | undefined;
let isPressedElsewhere = false;

/** The actions with a line before each group but the first. */
const items = computed(() =>
  props.actions.map((action, index) => ({
    ...action,
    startsGroup: index > 0 && props.actions[index - 1]?.group !== action.group,
  })),
);

function isOnAnchor({ target }: Event): boolean {
  const { anchor } = props;
  return anchor instanceof Element && target instanceof Node && anchor.contains(target);
}

/** The button that opened the menu closes it itself. */
function handleInteractOutside(event: Event): void {
  if (isOnAnchor(event)) event.preventDefault();
}

/** The event about the focus, which follows, does not tell why the menu closes. */
function handlePressOutside(event: Event): void {
  isPressedElsewhere = !isOnAnchor(event);
}

async function handleCloseFocus(event: Event): Promise<void> {
  event.preventDefault();
  const action = chosenAction;
  chosenAction = undefined;
  if (!isPressedElsewhere) emit("closed");
  isPressedElsewhere = false;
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
        class="menu-surface z-50 max-h-(--reka-dropdown-menu-content-available-height) w-[min(267px,100vw-1rem)] max-w-[calc(100vw-1rem)] overflow-y-auto rounded-2xl bg-popover px-1 py-2 text-sm text-popover-foreground shadow-menu outline-none"
        @pointer-down-outside="handlePressOutside"
        @interact-outside="handleInteractOutside"
        @close-auto-focus="handleCloseFocus"
      >
        <template v-for="action in items" :key="action.id">
          <DropdownMenuSeparator v-if="action.startsGroup" class="-mx-1 my-1 h-px bg-border-low" />
          <DropdownMenuItem
            class="flex touch-target cursor-pointer items-center gap-1 rounded-md px-2 py-1.5 data-highlighted:bg-accent data-highlighted:text-accent-foreground"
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
