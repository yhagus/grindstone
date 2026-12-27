<script setup lang="ts" generic="Item extends { id: string; label: string }">
import { ArrowDown, ArrowUp } from "@lucide/vue";

import { navigationMessages } from "~/messages/navigation";

/**
 * A titled list whose items change places with buttons, which work alike with a mouse, a finger and the
 * keyboard. The default slot holds what else can be done with an item, beside its buttons, and `below`
 * what needs a line of its own. `label` shows more of the item than its label. With `isFixed`, the items
 * have an order that nobody can change.
 */
const props = defineProps<{
  title: string;
  items: Item[];
  empty?: string;
  isFixed?: boolean;
}>();
const emit = defineEmits<{ move: [id: string, step: -1 | 1] }>();
defineSlots<{
  default?(props: { item: Item }): unknown;
  label?(props: { item: Item }): unknown;
  below?(props: { item: Item }): unknown;
}>();

const messages = useMessages(navigationMessages);
const titleId = useId();
const titleElement = useTemplateRef("titleElement");
/** Read out after each move. */
const announcement = ref("");

async function handleMove(item: Item, step: -1 | 1, event: MouseEvent): Promise<void> {
  // The buttons at both ends stay in place for the focus, but there is nowhere to go.
  if (!props.items[props.items.indexOf(item) + step]) return;
  const button = event.currentTarget;
  const placeBefore = findPlace(item.id);
  emit("move", item.id, step);
  await nextTick();
  const place = findPlace(item.id);
  // Whoever holds the list can leave it as it is.
  if (place === placeBefore) return;
  announcement.value = messages.value.customize.moved(item.label, place, props.items.length);
  // Moving the row takes the focus from its button.
  if (button instanceof HTMLElement) button.focus();
}

function findPlace(itemId: string): number {
  return props.items.findIndex(({ id }) => id === itemId) + 1;
}

watch(
  // A row can also go when another one takes its place, which leaves their number as it is.
  () => props.items.map(({ id }) => id).join(),
  async () => {
    const { activeElement } = document;
    await nextTick();
    // The button that removed a row had the focus and is gone. An open dialog then takes the focus.
    if (activeElement && !activeElement.isConnected) titleElement.value?.focus();
  },
);
</script>

<template>
  <section :aria-labelledby="titleId" class="min-w-0 space-y-2">
    <h3 :id="titleId" ref="titleElement" tabindex="-1" class="font-semibold">
      {{ title }}
    </h3>
    <p role="status" class="sr-only">{{ announcement }}</p>
    <ul v-if="items.length > 0" class="divide-y border-y text-sm">
      <li v-for="(item, index) in items" :key="item.id" class="py-1.5">
        <div class="flex items-center gap-1 max-sm:flex-wrap">
          <span class="mr-auto min-w-0 font-medium wrap-anywhere max-sm:basis-full">
            <slot name="label" :item="item">{{ item.label }}</slot>
          </span>
          <template v-if="!isFixed">
            <Button
              type="button"
              variant="ghost"
              size="icon-sm"
              class="touch-target aria-disabled:opacity-50"
              :aria-label="messages.customize.moveUp(item.label)"
              :aria-disabled="index === 0"
              @click="handleMove(item, -1, $event)"
            >
              <ArrowUp aria-hidden="true" />
            </Button>
            <Button
              type="button"
              variant="ghost"
              size="icon-sm"
              class="touch-target aria-disabled:opacity-50"
              :aria-label="messages.customize.moveDown(item.label)"
              :aria-disabled="index === items.length - 1"
              @click="handleMove(item, 1, $event)"
            >
              <ArrowDown aria-hidden="true" />
            </Button>
          </template>
          <slot :item="item" />
        </div>
        <slot name="below" :item="item" />
      </li>
    </ul>
    <p v-else class="text-sm text-muted-foreground">{{ empty }}</p>
  </section>
</template>
