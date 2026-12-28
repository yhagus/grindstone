<script setup lang="ts">
import { CalendarClock, CircleAlert } from "@lucide/vue";

import { workItemScheduleMessages } from "~/messages/workItemSchedule";
import type { Dependency } from "~/utils/workItemDependencies";

/**
 * Names a work item beside its bar, or above it with its dates. It has the buttons for the dates and for the
 * relationships that say an order.
 */
defineProps<{
  item: WorkItem;
  placeKey: string;
  properties: readonly string[];
  dependencies: readonly Dependency[];
  /** The ID for the text of the dependencies, which describes the bar. */
  dependenciesId: string;
  isStacked: boolean;
  canReschedule: boolean;
  isRefused: boolean;
}>();
const emit = defineEmits<{ edit: [anchor: HTMLElement] }>();

const route = useRoute();
const messages = useMessages(workItemScheduleMessages);
const describeDates = useItemDateTexts();
const { isSelected, select, describeProperty } = useWorkItemContext();

function handleEdit({ currentTarget }: MouseEvent): void {
  if (currentTarget instanceof HTMLElement) emit("edit", currentTarget);
}
</script>

<template>
  <div
    :data-place="placeKey"
    class="flex h-full items-center gap-1 pr-1 pl-2"
    :class="{ 'bg-secondary': isSelected(placeKey) && !isStacked }"
    @focusin="select(placeKey)"
  >
    <div class="min-w-0 flex-1">
      <!-- The bar is the stop for Tab. -->
      <NuxtLink
        :to="toOpenWorkItem(route.query, item.key)"
        :replace="Boolean(route.query.item)"
        tabindex="-1"
        :title="
          [nameWorkItem(item), ...properties.map((key) => describeProperty(item, key))]
            .filter(Boolean)
            .join(' · ')
        "
        class="block truncate text-sm font-medium hover:underline"
      >
        <span class="mr-1.5 text-xs font-normal text-muted-foreground">{{ item.key }}</span
        >{{ item.title }}
      </NuxtLink>
      <p v-if="isStacked" class="truncate text-xs text-muted-foreground">
        {{ describeDates(item) }}
      </p>
    </div>
    <CircleAlert v-if="isRefused" class="size-4 shrink-0 text-destructive" aria-hidden="true" />
    <WorkItemDependencies
      v-if="dependencies.length > 0"
      :item="item"
      :dependencies="dependencies"
      :text-id="dependenciesId"
    />
    <Button
      v-if="canReschedule"
      type="button"
      variant="ghost"
      size="icon-sm"
      class="touch-target shrink-0 text-muted-foreground"
      aria-haspopup="dialog"
      aria-keyshortcuts="F2"
      :aria-label="messages.change(item.key)"
      :aria-describedby="isRefused ? toRefusalId(item.id) : undefined"
      :title="messages.change(item.key)"
      @click="handleEdit"
    >
      <CalendarClock aria-hidden="true" />
    </Button>
  </div>
</template>
