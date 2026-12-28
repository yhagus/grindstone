<script setup lang="ts">
import { CircleAlert, CircleCheck, CircleDashed, CircleDot, CircleX } from "@lucide/vue";

import type { WeekBar } from "~/utils/workItemCalendar";

/** A work item over its days in one week of the calendar. Its link opens it over the page. */
const props = defineProps<{
  bar: WeekBar<WorkItem>;
  isMovable: boolean;
  isRefused: boolean;
}>();

const EFFECT_ICONS = {
  not_started: CircleDashed,
  in_progress: CircleDot,
  completed: CircleCheck,
  cancelled: CircleX,
};

const route = useRoute();
const { isSelected, describeProperty } = useWorkItemContext();
const item = computed(() => props.bar.item);
const isCurrent = computed(() => isSelected(toScheduledPlaceKey(item.value.id)));
const status = computed(() => describeProperty(item.value, "status"));
</script>

<template>
  <div
    :data-place="toScheduledPlaceKey(item.id)"
    class="flex h-[22px] items-center gap-1 rounded-sm border bg-card text-xs text-foreground select-none [-webkit-touch-callout:none] hover:bg-accent has-focus-visible:outline-2 has-focus-visible:outline-ring"
    :class="{
      'cursor-grab': isMovable,
      'rounded-l-none border-l-0': bar.isContinued,
      'rounded-r-none border-r-0': bar.goesOn,
      'border-primary': isCurrent && !isRefused,
      'border-destructive': isRefused,
    }"
    @dragstart.prevent
  >
    <NuxtLink
      :data-item-id="item.id"
      :to="toOpenWorkItem(route.query, item.key)"
      :replace="Boolean(route.query.item)"
      :aria-current="isCurrent || undefined"
      :aria-describedby="isRefused ? toRefusalId(item.id) : undefined"
      aria-keyshortcuts="F2"
      :title="[nameWorkItem(item), status].filter(Boolean).join(' · ')"
      tabindex="-1"
      class="flex size-full min-w-0 items-center gap-1 px-1 font-medium outline-none"
    >
      <CircleAlert v-if="isRefused" class="size-3.5 shrink-0 text-destructive" aria-hidden="true" />
      <component
        :is="EFFECT_ICONS[item.status.effect]"
        v-else
        class="size-3.5 shrink-0"
        :style="item.status.effect === 'not_started' ? undefined : { color: item.status.color }"
        aria-hidden="true"
      />
      <span class="truncate">{{ item.title }}</span>
    </NuxtLink>
  </div>
</template>
