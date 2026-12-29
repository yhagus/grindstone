<script setup lang="ts">
import { timesheetMessages } from "~/messages/timesheets";

/** Compares the time on each work item of a timesheet with its estimate. */
const props = defineProps<{
  slug: string;
  items: readonly TimesheetItem[];
  hoursPerDay: number;
  seesOnlyOwn: boolean;
}>();

const messages = useMessages(timesheetMessages);
const { formatDuration } = useDurations();
const toItem = useWorkItemLink(props.slug);
const titleId = useId();
const hintId = useId();
const frame = useTemplateRef("frame");

const { shown, nextCount, showMore } = useShownRows(() => props.items, frame);
const rows = computed(() =>
  shown.value.map((item) => ({
    ...item,
    estimateText: describeEstimate(item.estimate),
    differenceText: describeDifference(item.estimate),
  })),
);

function describeEstimate(estimate: TimesheetItem["estimate"]): string {
  const texts = messages.value.estimates;
  if (!estimate) return texts.none;
  const { label, unit, seconds } = estimate;
  if (unit === "POINTS") return texts.points(label);
  if (seconds === undefined) return label;
  const time = formatDuration(seconds);
  return unit === "DAYS" ? texts.days(label, time) : time;
}

function describeDifference(estimate: TimesheetItem["estimate"]): string {
  const { none, notComparable, exact, over, under } = messages.value.estimates;
  if (!estimate) return none;
  const difference = estimate.differenceSeconds;
  if (difference === undefined) return notComparable;
  if (difference === 0) return exact;
  const time = formatDuration(Math.abs(difference));
  return difference > 0 ? over(time) : under(time);
}
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-3">
    <h3 :id="titleId" class="text-base font-semibold">{{ messages.estimates.title }}</h3>
    <p :id="hintId" class="max-w-3xl text-sm text-muted-foreground">
      {{ seesOnlyOwn ? messages.estimates.recordedHintOwn : messages.estimates.recordedHint }}
      {{ messages.estimates.unitsHint(hoursPerDay) }}
    </p>
    <div
      ref="frame"
      role="region"
      tabindex="0"
      :aria-labelledby="titleId"
      :aria-describedby="hintId"
      class="relative overflow-x-auto rounded-md border"
    >
      <table :aria-labelledby="titleId" class="w-full text-left text-sm">
        <thead>
          <tr class="border-b">
            <th scope="col" class="p-2 font-medium">{{ messages.estimates.item }}</th>
            <th scope="col" class="p-2 font-medium">{{ messages.estimates.project }}</th>
            <th scope="col" class="p-2 text-right font-medium">
              {{ messages.estimates.inPeriod }}
            </th>
            <th scope="col" class="p-2 text-right font-medium">
              {{ messages.estimates.recorded }}
            </th>
            <th scope="col" class="p-2 font-medium">{{ messages.estimates.estimate }}</th>
            <th scope="col" class="p-2 font-medium">{{ messages.estimates.difference }}</th>
          </tr>
        </thead>
        <tbody class="divide-y">
          <tr v-for="item in rows" :key="item.id">
            <th scope="row" class="min-w-48 p-2 font-normal wrap-anywhere">
              <NuxtLink
                :to="toItem(item.key)"
                class="inline-flex touch-target items-center rounded-sm underline-offset-4 hover:underline"
              >
                {{ nameWorkItem(item) }}
              </NuxtLink>
            </th>
            <td class="min-w-32 p-2 wrap-anywhere">{{ item.project.name }}</td>
            <td class="p-2 text-right whitespace-nowrap tabular-nums">
              {{ formatDuration(item.seconds) }}
            </td>
            <td class="p-2 text-right whitespace-nowrap tabular-nums">
              {{ formatDuration(item.recordedSeconds) }}
            </td>
            <td class="min-w-32 p-2 wrap-anywhere">{{ item.estimateText }}</td>
            <td class="min-w-40 p-2 tabular-nums">{{ item.differenceText }}</td>
          </tr>
        </tbody>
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
