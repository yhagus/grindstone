<script setup lang="ts">
import { CircleCheck, CircleX } from "@lucide/vue";

import { recurringWorkItemMessages } from "~/messages/recurringWorkItems";

/** One date of a schedule: its work item, or why there is none and what helps. */
const props = defineProps<{
  workspaceSlug: string;
  occurrence: RecurringWorkItemOccurrence;
  /** The API tries nothing again for a paused schedule. */
  isPaused: boolean;
  /** Tries the date again. It returns what came of that, which can be another failure. */
  retry: () => Promise<RecurringWorkItemOccurrence>;
}>();

const messages = useMessages(recurringWorkItemMessages);
const { formatDateTime, formatLocalDateTime } = useDates();
const { nameField } = useWorkItemFieldNames();
const { describeRetryRefusal } = useRecurringWorkItemRefusals();

const date = computed(() => formatLocalDateTime(props.occurrence.scheduled.localTime));

const missingFields = computed(() => nameRefusedFields(true));
const impossibleFields = computed(() => nameRefusedFields(false));

function nameRefusedFields(isMissing: boolean): string {
  const fields = props.occurrence.failure?.fields ?? [];
  return fields
    .filter((field) => field.isMissing === isMissing)
    .map(({ key, name }) => name ?? nameField(key) ?? key)
    .join(", ");
}

/** What came of the last retry, to be read out. */
const notice = ref("");
const noticeElement = useTemplateRef("noticeElement");

async function handleRetry(): Promise<void> {
  notice.value = "";
  const { state } = await props.retry();
  notice.value = messages.value.occurrences.retried[state];
  await nextTick();
  // The button that had the focus goes with the failure.
  if (document.activeElement === document.body) noticeElement.value?.focus();
}
</script>

<template>
  <li class="grid gap-x-8 gap-y-3 py-3 md:grid-cols-[1fr_auto]">
    <div class="min-w-0 space-y-1">
      <p class="flex flex-wrap gap-x-3">
        <time :datetime="occurrence.scheduled.at" class="font-medium">{{ date }}</time>
        <!-- It changes with the clocks of the zone. -->
        <span class="text-muted-foreground">
          {{ messages.preview.offset(occurrence.scheduled.utcOffset) }}
        </span>
      </p>
      <template v-if="occurrence.failure">
        <p class="flex items-start gap-1 wrap-anywhere text-destructive">
          <CircleX aria-hidden="true" class="size-4 shrink-0" />
          {{ messages.occurrences.reasons[occurrence.failure.reason] }}
        </p>
        <p v-if="missingFields" class="wrap-anywhere">
          {{ messages.occurrences.missingFields(missingFields) }}
        </p>
        <p v-if="impossibleFields" class="wrap-anywhere">
          {{ messages.occurrences.impossibleFields(impossibleFields) }}
        </p>
        <p v-if="occurrence.failure.hasHiddenFields">{{ messages.occurrences.hiddenFields }}</p>
        <p>{{ messages.occurrences.repairs[occurrence.failure.reason] }}</p>
        <p class="text-muted-foreground">
          {{ messages.occurrences.attempted(formatDateTime(occurrence.attemptedAt)) }}
        </p>
      </template>
      <p v-else class="flex items-start gap-1 wrap-anywhere">
        <CircleCheck aria-hidden="true" class="size-4 shrink-0 text-success" />
        <NuxtLink
          v-if="occurrence.item"
          :to="toWorkItemPath(workspaceSlug, occurrence.item.key)"
          class="inline-flex touch-target items-center rounded-sm font-medium underline underline-offset-4"
        >
          {{ nameWorkItem(occurrence.item) }}
        </NuxtLink>
        <template v-else>{{ messages.occurrences.itemUnavailable }}</template>
      </p>
      <p
        ref="noticeElement"
        role="status"
        tabindex="-1"
        :class="notice ? 'outline-none' : 'sr-only'"
      >
        {{ notice }}
      </p>
    </div>
    <RowAction
      v-if="occurrence.failure"
      :label="messages.occurrences.retry"
      :subject="date"
      :is-locked="isPaused"
      :run="handleRetry"
      :explain="describeRetryRefusal"
    />
  </li>
</template>
