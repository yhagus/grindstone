<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { timeTrackingMessages } from "~/messages/timeTracking";

/**
 * Records time by hand, or corrects `entry`. When somebody else changes that meanwhile, the input stays on top
 * of the new state and nothing is saved before the user sends it again.
 */
const props = defineProps<{
  /** Absent for new time. */
  entry?: TimeEntry;
  /** Why the input cannot be saved any more. It stays until the user discards it. */
  blocked?: string;
  /** Ends once `entry` can have the state after that, also after a refusal. */
  send: (correction: TimeEntryCorrection) => Promise<void>;
}>();
const emit = defineEmits<{ close: [] }>();

interface TimeEntryInput {
  description: string;
  periods: WorkPeriod[];
}

const messages = useMessages(timeTrackingMessages);
const { describeApiError } = useApiErrorMessages();
const { explainTimeRefusal } = useTimeEntryRefusals();
const { formatDateTimeRange } = useDates();
const { preferences } = usePreferences();
const form = useTemplateRef("form");

/** Where the times count. It stays while the form is open. */
const timeZone = preferences.value.timeZone || readDeviceTimeZone();
const createPeriod = (): WorkPeriod => createWorkPeriod(readToday(new Date(), timeZone));
const firstPeriod = createPeriod();
/** The API takes other times only for an entry that is recorded. */
const hasPeriods = computed(() => !props.entry || props.entry.state === "recorded");
const storedSpans = computed(() =>
  props.entry && hasPeriods.value ? listWorkedSpans(props.entry) : [],
);

const { content, isEdited, edits, contested, isContested, save } = useRebasedEdit(
  (): TimeEntryInput => ({
    description: props.entry?.description ?? "",
    periods: props.entry
      ? storedSpans.value.map((span) => toWorkPeriod(span, timeZone))
      : [firstPeriod],
  }),
);
reportUnsavedEdits(isEdited);
watch(
  () => props.blocked,
  (reason) => {
    if (reason && !isEdited.value) emit("close");
  },
  { immediate: true },
);

/** Whether the user tried to send the form as it is, which tells them what is missing. */
const wasTried = ref(false);
const isDescriptionMissing = computed(
  () =>
    content.value.description.trim() === "" &&
    (!props.entry || edits.value.description !== undefined),
);
const spans = computed(() =>
  content.value.periods.map((period) => readWorkPeriod(period, timeZone, storedSpans.value)),
);
const arePeriodsSent = computed(() => !props.entry || edits.value.periods !== undefined);
const isIncomplete = computed(
  () =>
    isDescriptionMissing.value ||
    (arePeriodsSent.value && (spans.value.length === 0 || spans.value.includes(undefined))),
);

const {
  isSubmitting,
  error,
  submit: submitForm,
} = useFormSubmission(async () => {
  await save(async () => {
    try {
      await props.send({
        description: edits.value.description?.trim(),
        intervals: arePeriodsSent.value
          ? spans.value.filter((span) => span !== undefined)
          : undefined,
      });
    } finally {
      await nextTick();
    }
  });
  // The user may have gone on while the request was on its way.
  if (!isEdited.value) emit("close");
});

async function handleSubmit(event: Event): Promise<void> {
  if (props.blocked || !isEdited.value) return;
  wasTried.value = true;
  if (!isIncomplete.value) return submitForm(event);
  await nextTick();
  if (form.value) focusFirstInvalidField(form.value);
}

const descriptionError = computed(() => {
  const { descriptionMissing, descriptionTooLong } = messages.value.form;
  if (wasTried.value && isDescriptionMissing.value) return descriptionMissing;
  return rejectedFields(error.value).includes("description") ? descriptionTooLong : undefined;
});
const periodsError = computed(() => {
  const { periodsMissing, periodsRefused } = messages.value.form;
  if (wasTried.value && arePeriodsSent.value && spans.value.length === 0) return periodsMissing;
  const isRefused = rejectedFields(error.value).some((field) => field.startsWith("intervals"));
  return isRefused ? periodsRefused : undefined;
});
/** Why the API refused the input, when nothing else here says so. */
const problem = computed(() => {
  const isExplained =
    descriptionError.value ?? periodsError.value ?? props.blocked ?? isContested.value;
  if (!error.value || isExplained) return undefined;
  return explainTimeRefusal(error.value) ?? describeApiError(error.value);
});
/** What is stored now in the fields that somebody else changed too. */
const storedNow = computed(() => {
  const { description, periods } = contested.value;
  return [
    ...(description === undefined ? [] : [description || messages.value.noDescription]),
    ...(periods ? storedSpans.value : []).map(({ startedAt, endedAt }) =>
      formatDateTimeRange(startedAt, endedAt),
    ),
  ];
});

function changePeriod(changed: WorkPeriod): void {
  const periods = content.value.periods.map((period) =>
    period.id === changed.id ? changed : period,
  );
  content.value = { ...content.value, periods };
}

function removePeriod(id: string): void {
  const periods = content.value.periods.filter((period) => period.id !== id);
  content.value = { ...content.value, periods };
  form.value?.focus();
}

function addPeriod(): void {
  content.value = { ...content.value, periods: [...content.value.periods, createPeriod()] };
}

onMounted(() => form.value?.querySelector("input")?.focus());
</script>

<template>
  <!-- The API validates the fields, so the browser's own messages are turned off. -->
  <form
    ref="form"
    tabindex="-1"
    :aria-label="entry ? messages.form.correctTitle : messages.form.add"
    class="space-y-4 rounded-md border p-3 outline-none"
    novalidate
    @submit.prevent="handleSubmit"
  >
    <TextField
      :model-value="content.description"
      name="description"
      autocomplete="off"
      :label="messages.form.description"
      :error="descriptionError"
      @update:model-value="content = { ...content, description: $event }"
    />
    <template v-if="hasPeriods">
      <p class="text-muted-foreground">
        {{ messages.form.timeZone(nameTimeZone(timeZone)) }} {{ messages.form.durationHint }}
      </p>
      <TimePeriodFields
        v-for="(period, index) in content.periods"
        :key="period.id"
        :period="period"
        :number="index + 1"
        :time-zone="timeZone"
        :stored="storedSpans"
        :error="
          wasTried && arePeriodsSent && !spans[index] ? messages.form.periodIncomplete : undefined
        "
        :is-removable="content.periods.length > 1"
        @change="changePeriod"
        @remove="removePeriod(period.id)"
      />
      <p v-if="periodsError" role="alert" class="text-destructive">{{ periodsError }}</p>
      <Button type="button" variant="outline" size="sm" class="touch-target" @click="addPeriod">
        {{ messages.form.addPeriod }}
      </Button>
    </template>
    <p v-else class="text-muted-foreground">{{ messages.form.openTimer }}</p>

    <Alert v-if="blocked || isContested || problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>
        <p>{{ blocked ?? problem ?? messages.form.changedMeanwhile }}</p>
        <ul v-if="!blocked && !problem" class="text-foreground">
          <li v-for="stored in storedNow" :key="stored" class="wrap-anywhere">{{ stored }}</li>
        </ul>
      </AlertDescription>
    </Alert>
    <div class="flex flex-wrap gap-2">
      <!-- Several of these forms can be open at once, so none has a primary button. -->
      <Button
        v-if="!blocked"
        type="submit"
        variant="outline"
        size="sm"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting || !isEdited"
      >
        <template v-if="isSubmitting">{{ messages.form.submitting }}</template>
        <template v-else>{{ entry ? messages.form.submit : messages.form.submitNew }}</template>
      </Button>
      <Button
        type="button"
        variant="outline"
        size="sm"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting"
        @click="isSubmitting || emit('close')"
      >
        {{ blocked ? messages.form.discard : messages.form.cancel }}
      </Button>
    </div>
  </form>
</template>
