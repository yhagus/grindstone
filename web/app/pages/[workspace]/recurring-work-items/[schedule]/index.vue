<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import type { components } from "~/generated/api";
import { recurringWorkItemMessages } from "~/messages/recurringWorkItems";
import { workItemMessages } from "~/messages/workItems";

/** One schedule: when it is due, what its work items start with and what became of its dates. Each further part is a section below. */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  tree: WorkspaceTree;
  schedule: RecurringWorkItem;
  show: (current: RecurringWorkItem) => Promise<void>;
  reload: () => Promise<void>;
}>();

const messages = useMessages(recurringWorkItemMessages);
const itemTexts = useMessages(workItemMessages);
const { formatCalendarDate, formatDateTime } = useDates();
const { nameList, describeSchedule, describeNext } = useRecurringWorkItemTexts();
const nameNewFields = useNewWorkItemFieldNames(props.workspace.id);
const detailsId = useId();
const valuesId = useId();

announceBreadcrumbs(() => [
  {
    label: props.schedule.name,
    path: toRecurringWorkItemPath(props.workspace.slug, props.schedule.id),
  },
]);

const obstacle = computed(() => findScheduleObstacle(props.tree, props.schedule));

const details = computed<{ name: string; value: string; to?: string; hint?: string }[]>(() => {
  const { schedule, tree, workspace } = props;
  const { list, recurrence, timeZone, startDate, endDate, responsible, updatedAt } = schedule;
  const { fields, page, monthEnd, withoutResponsible } = messages.value;
  const place = tree.find(list.id);
  return [
    {
      name: fields.list,
      value: nameList(tree, list),
      to: place && findEntryPath(workspace.slug, place),
    },
    {
      name: page.repeats,
      value: describeSchedule(schedule),
      hint:
        meansMonthEnd(recurrence) && recurrence.day !== undefined
          ? monthEnd(recurrence.day)
          : undefined,
    },
    { name: fields.timeZone, value: nameTimeZone(timeZone) },
    { name: fields.startDate, value: formatCalendarDate(startDate) },
    { name: page.lastDay, value: endDate ? formatCalendarDate(endDate) : fields.noEnd },
    { name: page.next, value: describeNext(schedule) },
    {
      name: page.responsible,
      value: responsible?.name ?? page.nobody,
      hint: responsible ? undefined : withoutResponsible,
    },
    { name: page.lastChange, value: formatDateTime(updatedAt) },
  ];
});

const values = computed(() => readSavedValues(props.schedule.values));
/** Everything besides the title, which stands on its own. */
const filledIn = computed(() =>
  nameNewFields(listFields(values.value).filter((field) => field !== "title")),
);

/** What the user did last with the schedule, to be read out. */
const notice = ref("");

async function handleChange(current: RecurringWorkItem, done: string): Promise<void> {
  await props.show(current);
  notice.value = done;
}

const removedNotice = useRemovedScheduleNotice();

async function handleRemoval(done: string): Promise<void> {
  removedNotice.value = done;
  await navigateTo(toRecurringWorkItemsPath(props.workspace.slug));
}
</script>

<template>
  <div class="space-y-10">
    <div class="space-y-4">
      <div class="space-y-2">
        <ScheduleStateMark :schedule="schedule" />
        <h1 class="text-3xl font-semibold tracking-tight wrap-anywhere">{{ schedule.name }}</h1>
      </div>
      <!-- It belongs to the page. Only what happens while it is open is an alert. -->
      <Alert v-if="obstacle" role="note">
        <CircleAlert aria-hidden="true" />
        <AlertDescription>{{ messages.obstacles[obstacle] }}</AlertDescription>
      </Alert>
      <p role="status" :class="notice ? 'text-sm wrap-anywhere' : 'sr-only'">{{ notice }}</p>
      <RecurringWorkItemActions
        :workspace="workspace"
        :schedule="schedule"
        :obstacle="obstacle"
        @changed="handleChange"
        @removed="handleRemoval"
        @outdated="reload"
      />
    </div>

    <section :aria-labelledby="detailsId" class="space-y-4">
      <h2 :id="detailsId" class="text-xl font-semibold">{{ messages.page.details }}</h2>
      <dl class="grid max-w-2xl gap-x-6 gap-y-3 text-sm sm:grid-cols-[auto_1fr]">
        <template v-for="{ name, value, to, hint } in details" :key="name">
          <dt class="text-muted-foreground max-sm:-mb-2">{{ name }}</dt>
          <dd class="space-y-1 wrap-anywhere">
            <NuxtLink
              v-if="to"
              :to="to"
              class="inline-flex touch-target items-center rounded-sm font-medium underline underline-offset-4"
            >
              {{ value }}
            </NuxtLink>
            <template v-else>{{ value }}</template>
            <p v-if="hint" class="text-muted-foreground">{{ hint }}</p>
          </dd>
        </template>
      </dl>
    </section>

    <section :aria-labelledby="valuesId" class="space-y-4">
      <h2 :id="valuesId" class="text-xl font-semibold">{{ messages.page.values }}</h2>
      <dl class="grid max-w-2xl gap-x-6 gap-y-3 text-sm sm:grid-cols-[auto_1fr]">
        <dt class="text-muted-foreground max-sm:-mb-2">{{ itemTexts.fields.title }}</dt>
        <dd class="wrap-anywhere">{{ values.title ?? itemTexts.unnamed }}</dd>
        <dt class="text-muted-foreground max-sm:-mb-2">{{ messages.page.filledIn }}</dt>
        <dd class="wrap-anywhere">{{ filledIn || messages.page.onlyTitle }}</dd>
      </dl>
      <p v-if="schedule.hasHiddenValues" class="text-sm">{{ messages.page.hiddenValues }}</p>
    </section>

    <ScheduleOccurrences :workspace="workspace" :schedule="schedule" :reload-schedule="reload" />
  </div>
</template>
