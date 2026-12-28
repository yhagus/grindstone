<script setup lang="ts">
import { TriangleAlert, Waypoints } from "@lucide/vue";
import { PopoverContent, PopoverPortal, PopoverRoot, PopoverTrigger } from "reka-ui";

import { workItemGanttMessages } from "~/messages/workItemGantt";
import type { Dependency } from "~/utils/workItemDependencies";

/**
 * A button that says how many relationships of a work item say an order, and opens them as a list. That names
 * also the ones with work items that the layout does not show, and says which ones the dates contradict.
 */
const props = defineProps<{
  item: WorkItem;
  dependencies: readonly Dependency[];
  /** The ID for the same as a text, which can describe another element. */
  textId?: string;
}>();
defineOptions({ inheritAttrs: false });

const route = useRoute();
const messages = useMessages(workItemGanttMessages);
const describeDates = useItemDateTexts();
const isOpen = ref(false);

const entries = computed(() =>
  props.dependencies.map(({ id, first, second, firstReading, secondReading, isContradicted }) => {
    const isFirst = first.id === props.item.id;
    const other = isFirst ? second : first;
    return {
      id,
      reading: isFirst ? firstReading : secondReading,
      other,
      dates: describeDates(other) ?? messages.value.dependencies.undated,
      isContradicted,
    };
  }),
);
const isContradicted = computed(() => entries.value.some((entry) => entry.isContradicted));
const text = computed(() =>
  entries.value
    .map(({ reading, other, dates, isContradicted: isWrong }) => {
      const sentence = `${reading} ${nameWorkItem(other)} (${dates}).`;
      return isWrong ? `${sentence} ${messages.value.dependencies.contradicted}` : sentence;
    })
    .join(" "),
);
const label = computed(() => {
  const { open, contradicted } = messages.value.dependencies;
  const count = open(props.item.key, entries.value.length);
  return isContradicted.value ? `${count}. ${contradicted}` : count;
});
</script>

<template>
  <PopoverRoot v-model:open="isOpen">
    <PopoverTrigger as-child>
      <Button
        type="button"
        variant="ghost"
        size="sm"
        class="touch-target shrink-0 gap-0.5 px-1 tabular-nums"
        :class="isContradicted ? 'text-warning' : 'text-muted-foreground'"
        :aria-label="label"
        :title="label"
        v-bind="$attrs"
      >
        <component :is="isContradicted ? TriangleAlert : Waypoints" aria-hidden="true" />{{
          entries.length
        }}
      </Button>
    </PopoverTrigger>
    <span v-if="textId" :id="textId" class="sr-only">{{ text }}</span>
    <PopoverPortal>
      <PopoverContent
        :aria-label="messages.dependencies.title(item.key)"
        :aria-labelledby="undefined"
        data-place-editor
        align="start"
        :side-offset="4"
        :collision-padding="8"
        class="workspace menu-surface z-50 max-h-(--reka-popover-content-available-height) w-80 max-w-[calc(100vw-1rem)] overflow-y-auto rounded-2xl bg-popover p-3 text-sm text-popover-foreground shadow-menu outline-none"
      >
        <p class="mb-2 font-medium">{{ messages.dependencies.title(item.key) }}</p>
        <ul class="space-y-2">
          <li
            v-for="{ id, reading, other, dates, isContradicted: isWrong } in entries"
            :key="id"
            class="wrap-anywhere"
          >
            <span class="text-muted-foreground">{{ `${reading} ` }}</span>
            <NuxtLink
              :to="toOpenWorkItem(route.query, other.key)"
              class="font-medium underline-offset-4 hover:underline"
              @click="isOpen = false"
              >{{ nameWorkItem(other) }}</NuxtLink
            >
            <span class="block text-xs text-muted-foreground">{{ dates }}</span>
            <span v-if="isWrong" class="flex items-center gap-1 text-xs font-medium text-warning">
              <TriangleAlert class="size-3.5 shrink-0" aria-hidden="true" />
              {{ messages.dependencies.contradicted }}
            </span>
          </li>
        </ul>
      </PopoverContent>
    </PopoverPortal>
  </PopoverRoot>
</template>
