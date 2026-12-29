<script setup lang="ts">
import { timesheetMessages } from "~/messages/timesheets";

interface TimesheetRow {
  id: string;
  name: string;
  time: WorkedTime;
}

/** Recorded time by day or week. Each group is a sum, followed by the rows that it consists of, if any. */
const props = defineProps<{
  title: string;
  /** Names what the rows are. */
  rowLabel: string;
  columns: readonly TimesheetColumn[];
  groups: readonly (TimesheetRow & { parts: readonly TimesheetRow[] })[];
  total: WorkedTime;
}>();

const messages = useMessages(timesheetMessages);
const { formatCalendarDate, formatWeekday } = useDates();
const titleId = useId();
const hintId = useId();
const frame = useTemplateRef("frame");

const { shown, nextCount, showMore } = useShownRows(() => props.groups, frame);

/** Without a column for its sum, the only week has it in the overall total. */
const totalLabel = computed(() =>
  props.columns.some(({ kind }) => kind === "week")
    ? messages.value.table.total
    : messages.value.table.weekTotal,
);
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-3">
    <h3 :id="titleId" class="text-base font-semibold">{{ title }}</h3>
    <p :id="hintId" class="text-sm text-muted-foreground">{{ messages.table.scrollHint }}</p>
    <div
      ref="frame"
      role="region"
      tabindex="0"
      :aria-labelledby="titleId"
      :aria-describedby="hintId"
      class="relative overflow-x-auto rounded-md border"
    >
      <table :aria-labelledby="titleId" class="w-full text-sm">
        <thead>
          <tr class="border-b">
            <th
              scope="col"
              class="sticky left-0 z-10 bg-background p-2 text-left align-bottom font-medium"
            >
              {{ rowLabel }}
            </th>
            <th
              v-for="{ kind, start } in columns"
              :key="`${kind} ${start}`"
              scope="col"
              class="p-2 text-right align-bottom font-medium whitespace-nowrap"
              :class="{ 'bg-muted': kind === 'week' }"
            >
              <span class="block text-xs text-muted-foreground">
                {{ kind === "week" ? messages.table.weekFrom : formatWeekday(start, "short") }}
              </span>
              {{ formatCalendarDate(start) }}
            </th>
            <th scope="col" class="p-2 text-right align-bottom font-semibold whitespace-nowrap">
              {{ totalLabel }}
            </th>
          </tr>
        </thead>
        <tbody v-for="group in shown" :key="group.id" class="border-b">
          <tr>
            <th
              :scope="group.parts.length > 0 ? 'rowgroup' : 'row'"
              class="sticky left-0 z-10 max-w-40 min-w-32 bg-background p-2 text-left font-medium wrap-anywhere sm:max-w-64 sm:min-w-48"
            >
              {{ group.name }}
            </th>
            <TimesheetCells :time="group.time" :columns="columns" class="font-medium" />
          </tr>
          <tr v-for="part in group.parts" :key="part.id">
            <th
              scope="row"
              class="sticky left-0 z-10 max-w-40 min-w-32 bg-background p-2 pl-6 text-left font-normal wrap-anywhere text-muted-foreground sm:max-w-64 sm:min-w-48"
            >
              {{ part.name }}
            </th>
            <TimesheetCells :time="part.time" :columns="columns" />
          </tr>
        </tbody>
        <tfoot>
          <tr>
            <th
              scope="row"
              class="sticky left-0 z-10 bg-background p-2 text-left font-semibold wrap-anywhere"
            >
              {{ messages.table.total }}
            </th>
            <TimesheetCells :time="total" :columns="columns" class="font-semibold" />
          </tr>
        </tfoot>
      </table>
    </div>
    <Button
      v-if="nextCount > 0"
      type="button"
      variant="outline"
      class="touch-target"
      @click="showMore"
    >
      {{ messages.table.showMore(nextCount) }}
    </Button>
  </section>
</template>
