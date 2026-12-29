<script setup lang="ts">
import { recurringWorkItemMessages } from "~/messages/recurringWorkItems";

/** The next dates of a schedule as the form has it, in the time zone of the schedule. */
const props = defineProps<{ workspaceId: string; content: RecurringWorkItemContent }>();

const messages = useMessages(recurringWorkItemMessages);
const { formatLocalDateTime } = useDates();
const titleId = useId();

const { preview, failure, reload } = useRecurrencePreview(props.workspaceId, () => props.content);
const { fields, problem } = useRecurringWorkItemErrors(failure);
/** What the user has to change first. */
const missing = computed(() => Object.values(fields.value));

const announcement = useSettledText(() => {
  const [first] = preview.value?.dates ?? [];
  if (first) return messages.value.preview.first(formatLocalDateTime(first.localTime));
  return failure.value ? messages.value.preview.impossible : undefined;
});
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-3 rounded-md border p-4">
    <h2 :id="titleId" class="text-sm font-semibold">{{ messages.preview.title }}</h2>
    <p role="status" class="sr-only">{{ announcement }}</p>
    <p v-if="!content.listId" class="text-sm text-muted-foreground">
      {{ messages.preview.withoutList }}
    </p>
    <template v-else-if="preview">
      <p class="text-sm text-muted-foreground">
        {{ messages.preview.detail(nameTimeZone(preview.timeZone)) }}
      </p>
      <ol class="space-y-1 text-sm">
        <li v-for="date in preview.dates" :key="date.at" class="flex flex-wrap gap-x-3">
          <time :datetime="date.at">{{ formatLocalDateTime(date.localTime) }}</time>
          <!-- It changes with the clocks of the zone. -->
          <span class="text-muted-foreground">{{ messages.preview.offset(date.utcOffset) }}</span>
        </li>
      </ol>
    </template>
    <div v-else-if="isVerdict(failure)" class="space-y-1 text-sm">
      <p>{{ messages.preview.impossible }}</p>
      <p v-for="text in missing" :key="text">{{ text }}</p>
      <p v-if="problem">{{ problem }}</p>
    </div>
    <LoadFailure v-else-if="failure" :error="failure" @retry="reload" />
    <p v-else class="text-sm text-muted-foreground">{{ messages.preview.loading }}</p>
  </section>
</template>
