<script setup lang="ts">
import { workItemMoveMessages } from "~/messages/workItemMoves";

/** A work item as a card in a layout of `<WorkItemList>`, with the box that chooses it. */
defineProps<{
  item: WorkItem;
  placeKey: string;
  properties: readonly string[];
}>();
/** What else belongs to the card, such as a button. */
defineSlots<{ default?(): unknown }>();

const moveTexts = useMessages(workItemMoveMessages);
const { isSelected, select, canChoose, isChosen, isFull, setChosen } = useWorkItemContext();
</script>

<template>
  <div class="flex items-start gap-3" :data-place="placeKey" @focusin="select(placeKey)">
    <Label v-if="canChoose(item)" class="touch-target justify-center pt-1">
      <Checkbox
        :model-value="isChosen(item.id)"
        :disabled="isFull && !isChosen(item.id)"
        @update:model-value="setChosen([item], $event)"
      />
      <span class="sr-only">{{ moveTexts.selection.choose(nameWorkItem(item)) }}</span>
    </Label>
    <WorkItemCard
      :item="item"
      :is-selected="isSelected(placeKey)"
      :properties="properties"
      class="min-w-0 flex-1"
    />
    <slot />
  </div>
</template>
