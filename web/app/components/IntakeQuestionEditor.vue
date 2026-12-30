<script setup lang="ts">
import { customFieldMessages } from "~/messages/customFields";
import { intakeMessages } from "~/messages/intake";

/** One question of an intake form. `refusedPaths` are the parts of it that the API refused. */
const props = defineProps<{ question: QuestionDraft; refusedPaths: readonly string[] }>();
const emit = defineEmits<{ change: [edits: Partial<QuestionDraft>] }>();

const messages = useMessages(intakeMessages);
const fieldTexts = useMessages(customFieldMessages);
const { describeInvalidValue } = useCustomFieldTexts();
const requiredId = useId();

const isOwn = computed(() => props.question.fieldId === undefined);
const ownTypes = computed(() =>
  Object.fromEntries(
    OWN_QUESTION_TYPES.map((type) => [type, messages.value.questions.types[type]]),
  ),
);
const decimalChoices = computed<Record<string, string>>(() =>
  Object.fromEntries(
    Array.from({ length: MOST_DECIMALS + 1 }, (_, amount) => [
      amount,
      fieldTexts.value.value.decimals(amount),
    ]),
  ),
);
/** The answer that a new request starts with, entered as in the form itself. */
const defaultField = computed(() => ({
  ...toDraftField(props.question),
  name: messages.value.questions.default,
}));
const hasNewOptions = computed(() => props.question.options.some(isDraftEntry));

function isRefused(path: string): boolean {
  return props.refusedPaths.includes(path);
}
const errors = computed(() => {
  const { invalid } = messages.value;
  const { optionsMissing, limitInvalid, maxInvalid } = fieldTexts.value.definition;
  return {
    field: isRefused("fieldId") ? invalid.field : undefined,
    label: isRefused("label") ? invalid.label : undefined,
    help: isRefused("help") ? invalid.help : undefined,
    options: isRefused("config.options") ? optionsMissing : undefined,
    min: isRefused("config.min") ? limitInvalid : undefined,
    max: isRefused("config.max") ? maxInvalid : undefined,
    defaultValue: isRefused("defaultValue") ? describeInvalidValue(defaultField.value) : undefined,
  };
});
const optionErrors = computed(() => {
  const places = props.refusedPaths.flatMap(
    (path) => /^config\.options\.(\d+)\./.exec(path)?.[1] ?? [],
  );
  const { optionInvalid } = fieldTexts.value.definition;
  return new Map(places.map((place) => [Number(place), optionInvalid]));
});

/** Another type has other options, limits and answers. */
function handleType(chosen: string): void {
  const type = OWN_QUESTION_TYPES.find((each) => each === chosen);
  if (type) emit("change", { type, options: [], defaultValue: null });
}

function handleOptions(options: CustomFieldOption[]): void {
  const { question } = props;
  const defaultValue = dropUnknownOptions(
    toDraftField({ ...question, options }),
    question.defaultValue,
  );
  emit("change", { options, defaultValue });
}
</script>

<template>
  <div class="space-y-5">
    <TextField
      :model-value="question.label"
      :label="messages.questions.label"
      name="question-label"
      autocomplete="off"
      :error="errors.label"
      @update:model-value="emit('change', { label: $event })"
    />
    <SelectField
      v-if="isOwn"
      :model-value="question.type"
      :name="messages.questions.type"
      :options="ownTypes"
      @update:model-value="handleType"
    />
    <p
      v-else
      class="text-sm outline-none"
      :class="errors.field ? 'text-destructive' : 'text-muted-foreground'"
      :tabindex="errors.field ? -1 : undefined"
      :aria-invalid="errors.field ? true : undefined"
    >
      {{ errors.field ?? messages.questions.fieldHint }}
    </p>
    <TextAreaField
      :model-value="question.help"
      :label="messages.questions.help"
      name="question-help"
      :error="errors.help"
      @update:model-value="emit('change', { help: $event })"
    />
    <div class="flex items-center gap-3">
      <Checkbox
        :id="requiredId"
        :model-value="question.isRequired"
        @update:model-value="emit('change', { isRequired: $event === true })"
      />
      <Label :for="requiredId" class="touch-target font-normal">
        {{ messages.questions.isRequired }}
      </Label>
    </div>
    <template v-if="hasOwnConfig(question)">
      <CustomFieldOptions
        v-if="hasOptions(question.type)"
        :model-value="question.options"
        :error="errors.options"
        :option-errors="optionErrors"
        @update:model-value="handleOptions"
      />
      <template v-else>
        <SelectField
          :model-value="question.decimals || String(MOST_DECIMALS)"
          :name="fieldTexts.definition.decimals"
          :options="decimalChoices"
          @update:model-value="emit('change', { decimals: $event })"
        />
        <TextField
          :model-value="question.min"
          :label="fieldTexts.definition.min"
          name="question-min"
          inputmode="decimal"
          autocomplete="off"
          :hint="fieldTexts.definition.limitHint"
          :error="errors.min"
          @update:model-value="emit('change', { min: $event })"
        />
        <TextField
          :model-value="question.max"
          :label="fieldTexts.definition.max"
          name="question-max"
          inputmode="decimal"
          autocomplete="off"
          :hint="fieldTexts.definition.limitHint"
          :error="errors.max"
          @update:model-value="emit('change', { max: $event })"
        />
      </template>
    </template>
    <div class="space-y-1">
      <CustomFieldInput
        :model-value="question.defaultValue"
        :field="defaultField"
        :error="errors.defaultValue"
        @update:model-value="emit('change', { defaultValue: $event })"
      />
      <p v-if="hasNewOptions" class="text-sm text-muted-foreground">
        {{ messages.questions.newOptionsHint }}
      </p>
    </div>
  </div>
</template>
