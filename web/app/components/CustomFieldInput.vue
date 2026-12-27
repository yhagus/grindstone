<script setup lang="ts">
import { customFieldMessages } from "~/messages/customFields";

/**
 * Enters a value for a custom field of any type. The model is the value as the API takes it, and `null`
 * for none. `label` replaces the name of the field. With `listId`, it offers the people who could be
 * assigned in that list, otherwise every member. Fields for work items only say what they are for.
 */
const props = defineProps<{
  field: CustomField;
  error?: string;
  isRequired?: boolean;
  label?: string;
  listId?: string;
}>();
const model = defineModel<CustomFieldValue>({ required: true });

const messages = useMessages(customFieldMessages);
const { describeLimits } = useCustomFieldTexts();
const workspace = useOpenWorkspace();

const type = computed(() => props.field.type);
const label = computed(() => {
  const name = props.label ?? props.field.name;
  return props.isRequired ? messages.value.value.required(name) : name;
});
const limits = computed(() => describeLimits(props.field));
const inputType = computed(() => {
  if (type.value === "url" || type.value === "email" || type.value === "date") return type.value;
  return "text";
});

const text = computed({
  get: () => (typeof model.value === "string" ? model.value : ""),
  set: (typed) => {
    // Around a sentence, the user may want spaces, but no other type has any.
    const isPlainText = type.value === "text" || type.value === "long_text";
    model.value = (isPlainText ? typed : typed.trim()) || null;
  },
});
const ids = computed({
  get: () => listValueIds(model.value),
  set: (chosen) => {
    model.value = chosen.length > 0 ? [...chosen] : null;
  },
});

type Answer = "" | "yes" | "no";
const answers = computed<Record<Answer, string>>(() => {
  const { none, yes, no } = messages.value.value;
  return { "": none, yes, no };
});
const answer = computed<Answer>({
  get: () => {
    if (typeof model.value !== "boolean") return "";
    return model.value ? "yes" : "no";
  },
  set: (chosen) => {
    model.value = chosen === "" ? null : chosen === "yes";
  },
});

const optionNames = computed<Record<string, string>>(() =>
  Object.fromEntries(props.field.config.options.map(({ id, name }) => [id, name])),
);

function findColor(optionId: string): string {
  return props.field.config.options.find(({ id }) => id === optionId)?.color ?? FIRST_COLOR;
}
</script>

<template>
  <TextAreaField
    v-if="type === 'long_text'"
    v-model="text"
    :label="label"
    :name="field.key"
    :error="error"
  />
  <CustomFieldDateTime
    v-else-if="type === 'date_time'"
    v-model="text"
    :label="label"
    :error="error"
  />
  <SelectField
    v-else-if="type === 'checkbox'"
    v-model="answer"
    :name="label"
    :options="answers"
    :error="error"
  />
  <SelectField
    v-else-if="type === 'select'"
    v-model="text"
    :name="label"
    :options="{ '': messages.value.none, ...optionNames }"
    :error="error"
  />
  <CheckboxGroup
    v-else-if="type === 'multi_select'"
    v-slot="{ value }"
    v-model="ids"
    :name="label"
    :options="optionNames"
    :error="error"
  >
    <ColorMark :color="findColor(value)" class="mr-2" />
  </CheckboxGroup>
  <template v-else-if="type === 'user' || type === 'users'">
    <CustomFieldPeople
      v-if="workspace"
      v-model="model"
      :workspace-id="workspace.id"
      :list-id="listId"
      :has-several="type === 'users'"
      :label="label"
      :error="error"
    />
  </template>
  <div v-else-if="type === 'work_items'" class="space-y-2 text-sm">
    <p class="font-medium">{{ label }}</p>
    <p class="text-muted-foreground">{{ messages.value.workItems }}</p>
  </div>
  <TextField
    v-else
    v-model="text"
    :label="label"
    :name="field.key"
    :type="inputType"
    :inputmode="limits ? 'decimal' : undefined"
    autocomplete="off"
    :hint="limits"
    :error="error"
  />
</template>
