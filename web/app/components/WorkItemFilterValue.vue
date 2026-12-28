<script setup lang="ts">
import { workItemFilterMessages } from "~/messages/workItemFilters";

/**
 * What a condition compares `field` with, in the controls that suit it. The operator decides how many operands
 * there are. `problemId` is the ID of the text that says what is wrong with them.
 */
defineProps<{
  workspaceId: string;
  place: QueryPlace;
  field: NamedQueryField;
  problemId?: string;
}>();
const operands = defineModel<readonly ConditionOperand[]>({ required: true });

const messages = useMessages(workItemFilterMessages);

const itemIds = computed({
  get: () => operands.value.flatMap(({ text }) => text ?? []),
  set: (ids: readonly string[]) => {
    operands.value = ids.map((text) => ({ text }));
  },
});

function nameOperand(index: number): string {
  if (operands.value.length < 2) return messages.value.value;
  return index === 0 ? messages.value.from : messages.value.to;
}

function replaceOperand(index: number, operand: ConditionOperand): void {
  operands.value = operands.value.with(index, operand);
}
</script>

<template>
  <WorkItemFilterChoices
    v-if="field.kind === 'choice' || field.kind === 'person'"
    v-model="operands"
    :workspace-id="workspaceId"
    :place="place"
    :field="field"
    :problem-id="problemId"
  />
  <WorkItemPicker
    v-else-if="field.kind === 'work_item'"
    v-model="itemIds"
    :workspace-id="workspaceId"
    :project-id="place.projectId"
    :label="field.name"
    :most="MOST_REFERENCES"
    :problem-id="problemId"
  />
  <div v-else class="flex min-w-0 flex-wrap gap-2">
    <template v-for="(operand, index) in operands" :key="index">
      <WorkItemFilterDate
        v-if="field.kind === 'date' || field.kind === 'moment'"
        :model-value="operand"
        :label="nameOperand(index)"
        :has-time="field.kind === 'moment'"
        :problem-id="problemId"
        @update:model-value="replaceOperand(index, $event)"
      />
      <NativeSelect
        v-else-if="field.kind === 'flag'"
        :model-value="String(operand.boolean)"
        class="w-full md:w-auto"
        :aria-label="nameOperand(index)"
        :aria-invalid="problemId ? true : undefined"
        :aria-describedby="problemId"
        @update:model-value="replaceOperand(index, { boolean: $event === 'true' })"
      >
        <option value="true">{{ messages.yes }}</option>
        <option value="false">{{ messages.no }}</option>
      </NativeSelect>
      <Input
        v-else
        :model-value="operand.text ?? ''"
        class="md:w-48 md:flex-1"
        :class="{ 'md:max-w-48': field.kind === 'number' }"
        :inputmode="field.kind === 'number' ? 'decimal' : 'text'"
        :aria-label="nameOperand(index)"
        :aria-invalid="problemId ? true : undefined"
        :aria-describedby="problemId"
        autocomplete="off"
        @update:model-value="replaceOperand(index, { text: String($event) })"
      />
    </template>
  </div>
</template>
