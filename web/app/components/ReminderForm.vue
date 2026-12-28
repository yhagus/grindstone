<script setup lang="ts">
import { reminderMessages } from "~/messages/reminders";

/** The fields of a reminder. The usual times fill in the date and time, which the user can still change. */
const props = defineProps<{
  session: ReminderSession;
  problems: ReminderProblems;
  isSending: boolean;
}>();
const emit = defineEmits<{ submit: [event: Event]; close: [] }>();
const note = defineModel<string>("note", { required: true });
const localTime = defineModel<string>("localTime", { required: true });

const messages = useMessages(reminderMessages);
const { describeSource } = useReminderTexts();
const { formatDateTime } = useDates();
const presetsId = useId();

const presets = computed(() =>
  props.session.presets.map((offered) => {
    const at = fromLocalDateTime(offered.localTime, props.session.timeZone) ?? "";
    return { ...offered, label: messages.value.preset[offered.preset](formatDateTime(at)) };
  }),
);
</script>

<template>
  <form class="min-w-0 space-y-4" novalidate @submit.prevent="emit('submit', $event)">
    <p v-if="session.source" class="text-sm font-medium wrap-anywhere">
      {{ describeSource(session.source) }}
    </p>
    <p v-if="problems.general" role="alert" class="text-sm text-destructive">
      {{ problems.general }}
    </p>
    <div class="space-y-2">
      <p :id="presetsId" class="text-xs font-medium">{{ messages.presets }}</p>
      <div role="group" :aria-labelledby="presetsId" class="flex flex-wrap gap-2">
        <Button
          v-for="offered in presets"
          :key="offered.preset"
          type="button"
          variant="outline"
          size="sm"
          class="touch-target aria-pressed:border-theme-border aria-pressed:bg-theme-subtle aria-pressed:text-theme-text"
          :aria-pressed="localTime === offered.localTime"
          @click="localTime = offered.localTime"
        >
          {{ offered.label }}
        </Button>
      </div>
    </div>
    <TextField
      v-model="localTime"
      type="datetime-local"
      name="localTime"
      :label="messages.moment"
      :hint="messages.timeZone(nameTimeZone(session.timeZone))"
      :error="problems.localTime"
    />
    <TextAreaField
      v-model="note"
      name="note"
      :label="session.source ? messages.noteOptional : messages.note"
      :error="problems.note"
    />
    <div class="flex flex-wrap gap-2">
      <Button
        type="submit"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSending"
      >
        {{ session.reminder ? messages.save : messages.submit }}
      </Button>
      <Button type="button" variant="outline" class="touch-target" @click="emit('close')">
        {{ messages.close }}
      </Button>
    </div>
  </form>
</template>
