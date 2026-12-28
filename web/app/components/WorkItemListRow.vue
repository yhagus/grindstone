<script setup lang="ts">
import { workItemMoveMessages } from "~/messages/workItemMoves";
import { workItemMessages } from "~/messages/workItems";

/**
 * A work item as a row of `<WorkItemRows>`, with a cell for each of `properties`. A compact row wraps its
 * cells below the title, for a screen without room for columns. The link opens the work item over the page.
 */
const props = defineProps<{
  item: WorkItem;
  placeKey: string;
  properties: readonly string[];
  isCompact: boolean;
}>();

const route = useRoute();
const messages = useMessages(workItemMessages);
const moveTexts = useMessages(workItemMoveMessages);
const { formatDate } = useDates();
const { isSelected, select, canChoose, isChosen, isFull, setChosen } = useWorkItemContext();

const isCurrent = computed(() => isSelected(props.placeKey));
</script>

<template>
  <div
    role="row"
    :data-place="placeKey"
    class="scroll-mt-28 scroll-mb-4 border-b text-xs hover:bg-accent max-md:scroll-mb-24"
    :class="[
      isCurrent && 'bg-secondary',
      isCompact
        ? 'flex flex-wrap items-center gap-x-4 gap-y-1 py-2 pr-2 pl-1'
        : 'grid min-h-9 items-center gap-x-2 py-1 pr-2 pl-1',
    ]"
    @focusin="select(placeKey)"
  >
    <div role="cell" class="grid min-h-4 min-w-4 place-items-center">
      <Label v-if="canChoose(item)" class="touch-target justify-center">
        <Checkbox
          :model-value="isChosen(item.id)"
          :disabled="isFull && !isChosen(item.id)"
          @update:model-value="setChosen([item], $event)"
        />
        <span class="sr-only">{{ moveTexts.selection.choose(nameWorkItem(item)) }}</span>
      </Label>
    </div>
    <div
      role="cell"
      class="flex min-w-0 flex-wrap items-baseline gap-x-2"
      :class="{ 'flex-[1_0_calc(100%-5rem)]': isCompact }"
    >
      <span class="shrink-0 text-muted-foreground tabular-nums">{{ item.key }}</span>
      <NuxtLink
        :data-item-id="item.id"
        :to="toOpenWorkItem(route.query, item.key)"
        :replace="Boolean(route.query.item)"
        :aria-current="isCurrent || undefined"
        class="flex touch-target min-w-0 flex-1 items-center rounded-sm text-sm font-medium wrap-anywhere underline-offset-4 hover:underline"
      >
        {{ item.title }}
      </NuxtLink>
      <span v-if="item.archivedAt" class="text-muted-foreground">
        {{ messages.list.archived(formatDate(item.archivedAt)) }}
      </span>
    </div>
    <WorkItemCell
      v-for="property in properties"
      :key="property"
      role="cell"
      :item="item"
      :property="property"
      :is-compact="isCompact"
    />
  </div>
</template>
