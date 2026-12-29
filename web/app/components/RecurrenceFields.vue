<script setup lang="ts">
import { recurringWorkItemMessages } from "~/messages/recurringWorkItems";

/** Chooses a pattern of dates, with only the inputs that it uses. `stored` is the saved one, if it differs. */
const props = defineProps<{ errors: RecurringWorkItemFieldErrors; stored?: RecurrenceContent }>();
const model = defineModel<RecurrenceContent>({ required: true });

const messages = useMessages(recurringWorkItemMessages);
const { preferences } = usePreferences();
const { formatWeekday } = useDates();
const { describeRecurrence } = useRecurringWorkItemTexts();

const storedHint = computed(
  () =>
    props.stored && messages.value.hints.storedNow(describeRecurrence(toRecurrence(props.stored))),
);
const weekdays = computed<Record<string, string>>(() =>
  Object.fromEntries(
    orderWeekdays(preferences.value.firstWeekday).map((weekday) => [
      weekday,
      formatWeekday(toWeekdayExample(weekday), "long"),
    ]),
  ),
);
const days = Object.fromEntries(
  Array.from({ length: LONGEST_MONTH }, (_, index) => [String(index + 1), String(index + 1)]),
);
const monthEndHint = computed(() => {
  const day = Number(model.value.day);
  const { pattern, unit } = model.value;
  return meansMonthEnd({ pattern, unit, day }) ? messages.value.monthEnd(day) : undefined;
});

function change(edits: Partial<RecurrenceContent>): void {
  model.value = { ...model.value, ...edits };
}
</script>

<template>
  <div class="space-y-5">
    <SelectField
      :model-value="model.pattern"
      :name="messages.fields.pattern"
      :options="messages.patterns"
      :hint="storedHint"
      @update:model-value="change({ pattern: $event })"
    />
    <div v-if="model.pattern === 'custom'" class="grid items-start gap-5 sm:grid-cols-2">
      <TextField
        :model-value="model.interval"
        type="number"
        name="interval"
        min="1"
        :max="LONGEST_INTERVAL"
        step="1"
        inputmode="numeric"
        :label="messages.fields.interval"
        :error="errors['recurrence.interval']"
        @update:model-value="change({ interval: $event })"
      />
      <SelectField
        :model-value="model.unit"
        :name="messages.fields.unit"
        :options="messages.units"
        @update:model-value="change({ unit: $event })"
      />
    </div>
    <CheckboxGroup
      v-if="usesWeekdays(model)"
      :model-value="model.weekdays"
      :name="messages.fields.weekdays"
      :options="weekdays"
      :hint="model.pattern === 'custom' ? messages.hints.firstWeek : undefined"
      :error="errors['recurrence.weekdays']"
      @update:model-value="change({ weekdays: sortWeekdays($event) })"
    />
    <SelectField
      v-if="model.pattern === 'quarterly'"
      :model-value="model.quarterMonth"
      :name="messages.fields.quarterMonth"
      :options="messages.fields.quarterMonths"
      :error="errors['recurrence.quarterMonth']"
      @update:model-value="change({ quarterMonth: $event })"
    />
    <SelectField
      v-if="usesDayOfMonth(model)"
      :model-value="model.day"
      :name="messages.fields.day"
      :options="days"
      :hint="monthEndHint"
      :error="errors['recurrence.day']"
      @update:model-value="change({ day: $event })"
    />
  </div>
</template>
