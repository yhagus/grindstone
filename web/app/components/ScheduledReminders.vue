<script setup lang="ts">
import { AlarmClock } from "@lucide/vue";

import type { components } from "~/generated/api";
import { reminderMessages } from "~/messages/reminders";

/** The reminders of the user that did not arrive yet, to change or cancel them. */
const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const messages = useMessages(reminderMessages);
const { describeApiError } = useApiErrorMessages();
const { preferences } = usePreferences();
const { openReminder } = useReminderForm();
const { reminders, failure, hasMore, loadMore, reload, cancel } = useReminders(props.workspace.id);
const frame = useTemplateRef("frame");
const titleId = useId();
useKeptFocus(frame, () => reminders.value);

const timeZone = computed(() => nameTimeZone(preferences.value.timeZone || readDeviceTimeZone()));
const isBusy = ref(false);
const outcome = ref("");
const problem = shallowRef<unknown>();
const problemText = computed(() => {
  if (!problem.value) return undefined;
  if (isRefusal(problem.value, "REMINDER_DELIVERED")) return messages.value.scheduled.delivered;
  if (isRefusal(problem.value, "NOT_FOUND")) return messages.value.problems.gone;
  return describeApiError(problem.value);
});

async function runAlone(change: () => Promise<void>, done = ""): Promise<void> {
  if (isBusy.value) return;
  isBusy.value = true;
  problem.value = undefined;
  outcome.value = "";
  try {
    await change();
    outcome.value = done;
  } catch (error) {
    problem.value = error;
  } finally {
    isBusy.value = false;
  }
}

async function handleCancel(reminder: Reminder): Promise<void> {
  await runAlone(() => cancel(reminder), messages.value.scheduled.cancelled);
  // Something else happened to it, which the list does not show yet.
  if (isVerdict(problem.value)) await reload();
}
</script>

<template>
  <section ref="frame" :aria-labelledby="titleId" tabindex="-1" class="space-y-3 outline-none">
    <div class="flex flex-wrap items-start justify-between gap-2">
      <div>
        <h2 :id="titleId" class="text-base font-semibold">{{ messages.scheduled.title }}</h2>
        <p class="text-sm text-muted-foreground">{{ messages.scheduled.detail(timeZone) }}</p>
      </div>
      <Button
        type="button"
        size="sm"
        class="touch-target"
        aria-haspopup="dialog"
        @click="openReminder()"
      >
        <AlarmClock aria-hidden="true" />
        {{ messages.scheduled.create }}
      </Button>
    </div>
    <p role="status" class="sr-only">{{ outcome }}</p>
    <p v-if="problemText" role="alert" class="text-sm text-destructive">{{ problemText }}</p>

    <LoadFailure v-if="failure" :error="failure" @retry="reload" />
    <p v-else-if="!reminders" role="status" class="text-sm text-muted-foreground">
      {{ messages.scheduled.loading }}
    </p>
    <p v-else-if="reminders.length === 0" class="text-sm text-muted-foreground">
      {{ messages.scheduled.none }}
    </p>
    <ul v-else :aria-labelledby="titleId" class="border-t">
      <ScheduledReminderRow
        v-for="reminder in reminders"
        :key="reminder.id"
        :workspace-slug="workspace.slug"
        :reminder="reminder"
        :is-locked="isBusy"
        @change="openReminder({ reminder })"
        @cancel="handleCancel(reminder)"
      />
    </ul>
    <Button
      v-if="hasMore"
      type="button"
      variant="outline"
      class="touch-target aria-disabled:opacity-50"
      :aria-disabled="isBusy"
      @click="runAlone(loadMore)"
    >
      {{ messages.scheduled.more }}
    </Button>
  </section>
</template>
