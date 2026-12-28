<script setup lang="ts">
import { ChevronLeft, ChevronRight } from "@lucide/vue";

import { workItemCalendarMessages } from "~/messages/workItemCalendar";
import type { DaySpan } from "~/utils/civilDays";

/** Says which days the calendar is about, and leads to others. */
defineProps<{ period: DaySpan }>();
const scale = defineModel<CalendarScale>("scale", { required: true });
const emit = defineEmits<{ step: [step: -1 | 1]; today: [] }>();

const messages = useMessages(workItemCalendarMessages);
const { formatMonth, formatCalendarDate } = useDates();
</script>

<template>
  <div class="flex flex-wrap items-center gap-2">
    <Button type="button" variant="outline" class="touch-target" @click="emit('today')">
      {{ messages.today }}
    </Button>
    <div class="flex">
      <Button
        type="button"
        variant="ghost"
        size="icon"
        class="touch-target"
        :aria-label="messages.previous[scale]"
        :title="messages.previous[scale]"
        @click="emit('step', -1)"
      >
        <ChevronLeft aria-hidden="true" />
      </Button>
      <Button
        type="button"
        variant="ghost"
        size="icon"
        class="touch-target"
        :aria-label="messages.next[scale]"
        :title="messages.next[scale]"
        @click="emit('step', 1)"
      >
        <ChevronRight aria-hidden="true" />
      </Button>
    </div>
    <h3 aria-live="polite" class="mr-auto text-base font-semibold">
      <template v-if="scale === 'month'">{{ formatMonth(period.first) }}</template>
      <template v-else>
        {{ formatCalendarDate(period.first) }} – {{ formatCalendarDate(period.last) }}
      </template>
    </h3>
    <ChoiceGroup
      v-model="scale"
      compact
      :name="messages.scale.label"
      :options="messages.scale.options"
    />
  </div>
</template>
