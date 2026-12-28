<script setup lang="ts">
import { workItemMoveMessages } from "~/messages/workItemMoves";

/** A work item in a layout of `<WorkItemList>`, with the box that chooses it. */
defineProps<{ item: WorkItem; properties: readonly string[]; isCard?: boolean }>();

const moveTexts = useMessages(workItemMoveMessages);
const { isSelected, select, canChoose, isChosen, isFull, setChosen } = useWorkItemContext();
</script>

<template>
  <div class="flex items-start gap-3" @focusin="select(item.id)">
    <Label v-if="canChoose(item)" class="touch-target justify-center pt-1">
      <Checkbox
        :model-value="isChosen(item.id)"
        :disabled="isFull && !isChosen(item.id)"
        @update:model-value="setChosen([item], $event)"
      />
      <span class="sr-only">{{ moveTexts.selection.choose(nameWorkItem(item)) }}</span>
    </Label>
    <WorkItemRow
      :item="item"
      :is-card="isCard"
      :is-selected="isSelected(item.id)"
      :properties="properties"
      class="min-w-0 flex-1"
    />
  </div>
</template>
