<script setup lang="ts">
import { ChevronLeft, ChevronRight } from "@lucide/vue";

import { timesheetMessages } from "~/messages/timesheets";

/** Chooses the period and the filters of the timesheet. */
const props = defineProps<{
  workspaceId: string;
  period: ReturnType<typeof useTimesheetPeriod>;
  /** Whether another person would leave nothing to see. */
  seesOnlyOwn: boolean;
}>();

const messages = useMessages(timesheetMessages);
const { formatCalendarDate } = useDates();
const { choice, span, query, filters, choose, showDays, step, filter, detail, showDetail } =
  props.period;
const { projects, people, nameProject, namePerson, isIncomplete } = useTimesheetNames(
  props.workspaceId,
);

const title = computed(() =>
  query.value
    ? `${formatCalendarDate(span.value.first)} – ${formatCalendarDate(span.value.last)}`
    : "",
);

const projectOptions = computed(() => {
  const { project } = filters.value;
  const chosen = project ? { [project]: nameProject(project) } : {};
  return { "": messages.value.filters.everyProject, ...chosen, ...projects.value };
});
const personOptions = computed(() => {
  const { person } = filters.value;
  const chosen = person ? { [person]: namePerson(person) } : {};
  return { "": messages.value.filters.everyone, ...chosen, ...people.value };
});
</script>

<template>
  <div class="space-y-4">
    <div class="flex flex-wrap items-start gap-4">
      <SelectField
        :model-value="choice"
        :name="messages.period.label"
        :options="messages.period.options"
        class="w-full sm:w-44"
        @update:model-value="choose"
      />
      <SelectField
        :model-value="filters.project"
        :name="messages.filters.project"
        :options="projectOptions"
        class="w-full sm:w-56"
        @update:model-value="filter('project', $event)"
      />
      <SelectField
        v-if="!seesOnlyOwn || filters.person"
        :model-value="filters.person"
        :name="messages.filters.person"
        :options="personOptions"
        :hint="isIncomplete ? messages.filters.peopleUnavailable : undefined"
        class="w-full sm:w-56"
        @update:model-value="filter('person', $event)"
      />
      <SelectField
        v-if="query && isLongPeriod(span)"
        :model-value="detail"
        :name="messages.columns.label"
        :options="messages.columns.options"
        class="w-full sm:w-44"
        @update:model-value="showDetail"
      />
    </div>
    <TimesheetDaysForm v-if="choice === 'custom'" :span="span" @submit="showDays" />
    <div class="flex flex-wrap items-center gap-2">
      <template v-if="query">
        <Button
          type="button"
          variant="ghost"
          size="icon"
          class="touch-target"
          :aria-label="messages.period.previous"
          :title="messages.period.previous"
          @click="step(-1)"
        >
          <ChevronLeft aria-hidden="true" />
        </Button>
        <Button
          type="button"
          variant="ghost"
          size="icon"
          class="touch-target"
          :aria-label="messages.period.next"
          :title="messages.period.next"
          @click="step(1)"
        >
          <ChevronRight aria-hidden="true" />
        </Button>
      </template>
      <h2 aria-live="polite" class="text-base font-semibold">{{ title }}</h2>
    </div>
  </div>
</template>
