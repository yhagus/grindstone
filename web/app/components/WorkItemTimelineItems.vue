<script setup lang="ts">
import { CalendarClock, ChevronDown } from "@lucide/vue";
import { PopoverContent, PopoverPortal, PopoverRoot, PopoverTrigger } from "reka-ui";

import { workItemScheduleMessages } from "~/messages/workItemSchedule";
import { workItemTimelineMessages } from "~/messages/workItemTimeline";
import type { ChartBar } from "~/utils/timeChart";

/**
 * How many work items a row of a Timeline has in the period, as a button that lists them. The list names also
 * those whose bars are too short for a title, and leads to their dates without dragging.
 */
const props = defineProps<{
  /** Whose work it is. */
  name: string;
  /** `undefined` while it is not known. */
  total: number | undefined;
  /** Only the loaded ones have a bar. */
  bars: readonly ChartBar[];
  canReschedule: (item: WorkItem) => boolean;
}>();
const emit = defineEmits<{ edit: [bar: ChartBar, anchor: HTMLElement] }>();

const route = useRoute();
const messages = useMessages(workItemTimelineMessages);
const scheduleTexts = useMessages(workItemScheduleMessages);
const describeDates = useItemDateTexts();
const isOpen = ref(false);
const opener = useTemplateRef("opener");
const countText = computed(() => {
  const { count, unknown } = messages.value;
  return props.total === undefined ? unknown : count(props.total);
});

/** The editor stands where the list was, so the list goes first. */
async function edit(bar: ChartBar): Promise<void> {
  isOpen.value = false;
  await nextTick();
  const button = opener.value?.querySelector("button");
  if (button) emit("edit", bar, button);
}
</script>

<template>
  <PopoverRoot v-model:open="isOpen">
    <span ref="opener" class="shrink-0">
      <PopoverTrigger as-child>
        <Button
          type="button"
          variant="ghost"
          size="sm"
          class="touch-target gap-0.5 px-1 text-muted-foreground tabular-nums"
          :aria-label="messages.on(name, countText)"
        >
          {{ countText }}<ChevronDown aria-hidden="true" />
        </Button>
      </PopoverTrigger>
    </span>
    <PopoverPortal>
      <PopoverContent
        :aria-label="messages.on(name, countText)"
        :aria-labelledby="undefined"
        data-place-editor
        align="end"
        :side-offset="4"
        :collision-padding="8"
        class="workspace menu-surface z-50 max-h-[min(24rem,var(--reka-popover-content-available-height))] w-80 max-w-[calc(100vw-1rem)] overflow-y-auto rounded-2xl bg-popover p-3 text-sm text-popover-foreground shadow-menu outline-none"
      >
        <p class="mb-2 font-medium wrap-anywhere">{{ name }}</p>
        <ul class="space-y-2">
          <li v-for="bar in bars" :key="bar.placeKey" class="flex items-center gap-1">
            <div class="min-w-0 flex-1 wrap-anywhere">
              <NuxtLink
                :to="toOpenWorkItem(route.query, bar.item.key)"
                class="font-medium underline-offset-4 hover:underline"
                @click="isOpen = false"
                >{{ nameWorkItem(bar.item) }}</NuxtLink
              >
              <span class="block text-xs text-muted-foreground">{{ describeDates(bar.item) }}</span>
            </div>
            <Button
              v-if="canReschedule(bar.item)"
              type="button"
              variant="ghost"
              size="icon-sm"
              class="touch-target shrink-0 text-muted-foreground"
              aria-haspopup="dialog"
              :aria-label="scheduleTexts.change(bar.item.key)"
              :title="scheduleTexts.change(bar.item.key)"
              @click="edit(bar)"
            >
              <CalendarClock aria-hidden="true" />
            </Button>
          </li>
        </ul>
        <p
          v-if="total !== undefined && bars.length < total"
          class="mt-2 text-xs text-muted-foreground"
        >
          {{ scheduleTexts.incomplete(bars.length, total) }}
        </p>
      </PopoverContent>
    </PopoverPortal>
  </PopoverRoot>
</template>
