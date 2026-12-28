<script setup lang="ts">
import { X } from "@lucide/vue";

import { workItemFilterMessages } from "~/messages/workItemFilters";

/**
 * One condition of `<WorkItemFilterBuilder>`: a field, how it is compared, and with what. `problem` is what
 * the API refused in it. A field that is gone is named by its key.
 */
const props = defineProps<{
  workspaceId: string;
  place: QueryPlace;
  fields: readonly NamedQueryField[];
  problem?: FilterProblem;
  position: string;
}>();
const condition = defineModel<FilterCondition>({ required: true });
const emit = defineEmits<{ remove: [] }>();

const messages = useMessages(workItemFilterMessages);
const problemId = useId();

const field = computed(() => props.fields.find(({ key }) => key === condition.value.field));
const isFieldGone = computed(() => condition.value.field !== "" && !field.value);
const standardFields = computed(() => props.fields.filter(({ custom }) => !custom));
const customFields = computed(() => props.fields.filter(({ custom }) => custom));

/** The part that has to change. */
const wrongPart = computed(() => (isFieldGone.value ? "field" : props.problem?.part));
const problemText = computed(() => {
  if (!wrongPart.value) return undefined;
  const { noField } = messages.value.problems;
  return condition.value.field === "" ? noField : messages.value.problems[wrongPart.value];
});

const operators = computed(() => {
  if (!field.value) return [];
  // One that the field does not have can come from a link.
  return [...new Set([...listOperators(field.value), condition.value.operator])];
});

function chooseField(key: string): void {
  const chosen = props.fields.find((offered) => offered.key === key);
  if (chosen) condition.value = changeField(condition.value, chosen);
}

function chooseOperator(operator: ConditionOperator): void {
  if (field.value) condition.value = changeOperator(condition.value, operator, field.value.kind);
}
</script>

<template>
  <div
    role="group"
    :aria-label="messages.condition(position)"
    :data-node-id="condition.id"
    class="grid grid-cols-[minmax(0,1fr)_auto] items-start gap-2 md:grid-cols-[minmax(0,11rem)_minmax(0,11rem)_minmax(0,1fr)_auto]"
  >
    <NativeSelect
      :model-value="condition.field"
      class="w-full"
      :class="{ 'md:col-span-2': !field }"
      :aria-label="messages.field"
      :aria-invalid="wrongPart === 'field' ? true : undefined"
      :aria-describedby="wrongPart === 'field' ? problemId : undefined"
      @update:model-value="chooseField"
    >
      <option v-if="!condition.field" value="" disabled>{{ messages.chooseField }}</option>
      <option v-if="isFieldGone" :value="condition.field" disabled>
        {{ messages.unavailableField(condition.field) }}
      </option>
      <optgroup :label="messages.standardFields">
        <option v-for="{ key, name } in standardFields" :key="key" :value="key">{{ name }}</option>
      </optgroup>
      <optgroup v-if="customFields.length > 0" :label="messages.customFields">
        <option v-for="{ key, name } in customFields" :key="key" :value="key">{{ name }}</option>
      </optgroup>
    </NativeSelect>
    <template v-if="field">
      <NativeSelect
        :model-value="condition.operator"
        class="w-full max-md:col-start-1"
        :aria-label="messages.operator"
        :aria-invalid="wrongPart === 'operator' ? true : undefined"
        :aria-describedby="wrongPart === 'operator' ? problemId : undefined"
        @update:model-value="chooseOperator"
      >
        <option v-for="operator in operators" :key="operator" :value="operator">
          {{ messages.operators[operator] }}
        </option>
      </NativeSelect>
      <WorkItemFilterValue
        v-if="condition.operator !== 'is_empty' && condition.operator !== 'is_not_empty'"
        :key="field.key"
        :model-value="listEditableOperands(condition)"
        :workspace-id="workspaceId"
        :place="place"
        :field="field"
        :problem-id="wrongPart === 'operands' ? problemId : undefined"
        class="max-md:col-start-1"
        @update:model-value="condition = { ...condition, operands: $event }"
      />
    </template>
    <Button
      type="button"
      variant="ghost"
      size="icon"
      class="col-start-2 touch-target md:col-start-4"
      :aria-label="messages.removeCondition(position)"
      :title="messages.removeCondition(position)"
      @click="emit('remove')"
    >
      <X aria-hidden="true" />
    </Button>
    <p v-if="problemText" :id="problemId" class="col-span-full text-sm text-destructive">
      {{ problemText }}
    </p>
  </div>
</template>
