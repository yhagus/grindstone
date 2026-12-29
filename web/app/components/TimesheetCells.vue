<script setup lang="ts">
import { timesheetMessages } from "~/messages/timesheets";

// Several cells take the attributes, such as `class`, each of them.
defineOptions({ inheritAttrs: false });

/** The cells of one row of a timesheet, for each of the columns and with the overall total at the end. */
const props = defineProps<{ time: WorkedTime; columns: readonly TimesheetColumn[] }>();

const messages = useMessages(timesheetMessages);
const { formatDuration } = useDurations();

const cells = computed(() => {
  const seconds = readColumnSeconds(props.time, props.columns);
  return props.columns.map((column, index) => ({ ...column, seconds: seconds[index] ?? 0 }));
});
</script>

<template>
  <td
    v-for="{ kind, start, seconds } in cells"
    :key="`${kind} ${start}`"
    v-bind="$attrs"
    class="p-2 text-right whitespace-nowrap tabular-nums"
    :class="{ 'bg-muted': kind === 'week' }"
  >
    <template v-if="seconds > 0">{{ formatDuration(seconds) }}</template>
    <template v-else>
      <span aria-hidden="true" class="text-muted-foreground">–</span>
      <span class="sr-only">{{ messages.table.nothing }}</span>
    </template>
  </td>
  <td v-bind="$attrs" class="p-2 text-right font-semibold whitespace-nowrap tabular-nums">
    {{ formatDuration(time.seconds) }}
  </td>
</template>
