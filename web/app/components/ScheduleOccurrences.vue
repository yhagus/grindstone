<script setup lang="ts">
import { recurringWorkItemMessages } from "~/messages/recurringWorkItems";

/** What became of the dates of a schedule, the latest first. The lists of schedules lead here. */
const props = defineProps<{
  workspace: { id: string; slug: string };
  schedule: RecurringWorkItem;
  /** Asks the API for the schedule again. */
  reloadSchedule: () => Promise<void>;
}>();

const messages = useMessages(recurringWorkItemMessages);
const { describeApiError } = useApiErrorMessages();
const route = useRoute();
const titleId = useId();
const section = useTemplateRef("section");
const list = useTemplateRef("list");
const moreFrame = useTemplateRef("moreFrame");

const { occurrences, failure, hasMore, loadMore, reload, retry } = useRecurringWorkItemOccurrences(
  props.workspace.id,
  props.schedule.id,
);
const {
  isSubmitting: isLoadingMore,
  error: moreError,
  submit: showMore,
} = useFormSubmission(
  useShowMore(moreFrame, {
    load: loadMore,
    readItems: () => occurrences.value ?? [],
    focusItem: ({ id }) =>
      list.value?.querySelector<HTMLElement>(`[data-occurrence="${id}"]`)?.focus(),
  }),
);

// The page above reads the schedule again by itself then.
useReadOnReturn(reload);
useReadAfter(() => props.schedule.next?.at, reloadBoth);

onMounted(() => {
  // The router finds no place for the address, because the schedule loads after the page has opened.
  if (route.hash !== `#${OCCURRENCES_ID}`) return;
  section.value?.focus({ preventScroll: true });
  section.value?.scrollIntoView();
});

/** The schedule comes first, so that no date is missing here that it has left behind. */
async function reloadBoth(): Promise<void> {
  await props.reloadSchedule();
  await reload();
}

async function handleRetry(occurrenceId: string): Promise<RecurringWorkItemOccurrence> {
  try {
    const current = await retry(occurrenceId);
    // It counts the dates that failed.
    await props.reloadSchedule();
    return current;
  } catch (error) {
    if (isVerdict(error)) await reloadBoth();
    throw error;
  }
}
</script>

<template>
  <section
    :id="OCCURRENCES_ID"
    ref="section"
    :aria-labelledby="titleId"
    tabindex="-1"
    class="scroll-mt-20 space-y-4 text-sm outline-none"
  >
    <h2 :id="titleId" class="text-xl font-semibold">{{ messages.occurrences.title }}</h2>
    <p v-if="schedule.failedOccurrences > 0">
      {{ messages.occurrences.failedHere(schedule.failedOccurrences) }}
      <template v-if="schedule.isPaused">{{ messages.occurrences.resumeFirst }}</template>
    </p>

    <LoadFailure v-if="failure" :error="failure" @retry="reload" />
    <p v-else-if="!occurrences" role="status" class="text-muted-foreground">
      {{ messages.occurrences.loading }}
    </p>
    <p v-else-if="occurrences.length === 0" class="text-muted-foreground">
      {{ messages.occurrences.empty }}
    </p>
    <ul v-else ref="list" class="max-w-4xl divide-y border-y">
      <ScheduleOccurrenceRow
        v-for="occurrence in occurrences"
        :key="occurrence.id"
        :workspace-slug="workspace.slug"
        :occurrence="occurrence"
        :is-paused="schedule.isPaused"
        :retry="() => handleRetry(occurrence.id)"
        :data-occurrence="occurrence.id"
        tabindex="-1"
        class="outline-none"
      />
    </ul>

    <p v-if="moreError" role="alert" class="text-destructive">{{ describeApiError(moreError) }}</p>
    <div ref="moreFrame" class="empty:hidden">
      <Button
        v-if="hasMore"
        type="button"
        variant="outline"
        size="sm"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isLoadingMore"
        @click="showMore"
      >
        {{ messages.occurrences.more }}
      </Button>
    </div>
  </section>
</template>
