<script setup lang="ts">
import { AlarmClock, AlarmClockOff, Pencil } from "@lucide/vue";

import { reminderMessages } from "~/messages/reminders";

/** A reminder that did not arrive yet. It asks before it cancels one, because its note goes with it. */
const props = defineProps<{ workspaceSlug: string; reminder: Reminder; isLocked: boolean }>();
const emit = defineEmits<{ change: []; cancel: [] }>();

const messages = useMessages(reminderMessages);
const { nameReminder, describeSource } = useReminderTexts();
const { formatDateTime } = useDates();
const cancelButton = useTemplateRef("cancelButton");
const question = useTemplateRef("question");
const questionId = useId();
const isAsking = ref(false);

const name = computed(() => nameReminder(props.reminder));
const source = computed(() => toReminderSourceLink(props.workspaceSlug, props.reminder.source));

async function ask(): Promise<void> {
  isAsking.value = true;
  await nextTick();
  question.value?.focus();
}

async function keep(): Promise<void> {
  isAsking.value = false;
  await nextTick();
  cancelButton.value?.querySelector("button")?.focus();
}
</script>

<template>
  <li
    :data-place="reminder.id"
    class="flex flex-wrap items-start gap-x-2 gap-y-1 border-b py-2 pr-1 text-sm hover:bg-accent"
  >
    <AlarmClock
      aria-hidden="true"
      class="mt-0.5 size-4 shrink-0 text-muted-foreground max-md:hidden"
    />
    <div class="min-w-0 flex-1 basis-48 space-y-1">
      <p class="wrap-anywhere whitespace-pre-line">{{ name }}</p>
      <p v-if="reminder.source" class="wrap-anywhere text-muted-foreground">
        <NuxtLink
          v-if="source"
          :to="source"
          class="inline-flex touch-target items-center rounded-sm underline underline-offset-4"
        >
          {{ describeSource(reminder.source) }}
        </NuxtLink>
        <template v-else>{{ describeSource(reminder.source) }}</template>
      </p>
      <p class="text-xs text-muted-foreground">
        <time :datetime="reminder.remindAt">{{ formatDateTime(reminder.remindAt) }}</time>
      </p>
    </div>
    <div class="ml-auto flex shrink-0 gap-1">
      <Button
        type="button"
        variant="ghost"
        size="icon-sm"
        class="touch-target"
        aria-haspopup="dialog"
        :aria-label="messages.scheduled.actionFor(messages.scheduled.change, name)"
        :title="messages.scheduled.change"
        @click="emit('change')"
      >
        <Pencil aria-hidden="true" />
      </Button>
      <span ref="cancelButton" class="inline-flex">
        <Button
          type="button"
          variant="ghost"
          size="icon-sm"
          class="touch-target"
          :aria-expanded="isAsking"
          :aria-label="messages.scheduled.actionFor(messages.scheduled.cancel, name)"
          :title="messages.scheduled.cancel"
          @click="ask"
        >
          <AlarmClockOff aria-hidden="true" />
        </Button>
      </span>
    </div>
    <div
      v-if="isAsking"
      ref="question"
      role="group"
      tabindex="-1"
      :aria-labelledby="questionId"
      class="basis-full space-y-3 rounded-md border bg-background p-3 outline-none"
      @keydown.esc.stop.prevent="keep"
    >
      <p :id="questionId">{{ messages.scheduled.question }}</p>
      <div class="flex flex-wrap gap-2">
        <Button
          type="button"
          variant="destructive"
          size="sm"
          class="touch-target aria-disabled:opacity-50"
          :aria-disabled="isLocked"
          @click="emit('cancel')"
        >
          {{ messages.scheduled.cancel }}
        </Button>
        <Button type="button" variant="outline" size="sm" class="touch-target" @click="keep">
          {{ messages.scheduled.keep }}
        </Button>
      </div>
    </div>
  </li>
</template>
