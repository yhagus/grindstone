<script setup lang="ts">
import { fieldSettingsMessages } from "~/messages/fieldSettings";

/** Edits what a project or list decides about one custom field. */
const props = defineProps<{
  workspaceId: string;
  kind: FieldPlace["kind"];
  row: FieldRow;
  /** The list, when that is the place. */
  listId?: string;
  rejection?: FieldRejection;
}>();
const emit = defineEmits<{
  decide: [decision: FieldDecision];
  change: [settings: Partial<Omit<FieldActivation, "decision">>];
}>();

const messages = useMessages(fieldSettingsMessages);
const { describeInvalidValue } = useCustomFieldTexts();
const { describeActivation, describeSettings } = useFieldSettingTexts(props.workspaceId);
const requiredId = useId();

const activation = computed(() => props.row.activation);
const decision = computed({
  get: () => activation.value.decision,
  set: (chosen) => emit("decide", chosen),
});
const decisions = computed<Partial<Record<FieldDecision, string>>>(
  () => messages.value.decisions[props.kind],
);
/** Where the settings come from while the list decides nothing itself. */
const inheritedNote = computed(() => {
  if (props.kind === "project" || activation.value.decision !== "inherited") return undefined;
  const { inherited } = props.row;
  const { unused, unknown, used } = messages.value.inherited;
  if (typeof inherited === "string") return { unused, unknown }[inherited];
  return used(describeSettings(inherited));
});
const storedNote = computed(() => {
  const { stored, field } = props.row;
  return stored && messages.value.storedNow(describeActivation(field, stored));
});
const defaultError = computed(() =>
  props.rejection === "default" ? describeInvalidValue(props.row.field) : undefined,
);
</script>

<template>
  <div role="group" :aria-label="row.field.name" class="space-y-4 py-4">
    <CustomFieldLabel :field="row.field" />
    <SelectField
      v-model="decision"
      class="max-w-xs"
      :name="messages.decision[kind]"
      :options="decisions"
      :hint="inheritedNote"
      :error="rejection === 'field' ? messages.fieldGone : undefined"
    />
    <template v-if="activation.decision === 'on'">
      <div class="flex items-center gap-2">
        <Checkbox
          :id="requiredId"
          :model-value="activation.isRequired"
          @update:model-value="emit('change', { isRequired: $event })"
        />
        <Label :for="requiredId" class="touch-target font-normal">{{ messages.isRequired }}</Label>
      </div>
      <CustomFieldInput
        v-if="canHaveDefault(row.field.type)"
        :model-value="activation.defaultValue"
        :field="row.field"
        :label="messages.defaultValue(row.field.name)"
        :error="defaultError"
        :list-id="listId"
        @update:model-value="emit('change', { defaultValue: $event })"
      />
      <p v-else class="text-sm text-muted-foreground">{{ messages.noDefault }}</p>
    </template>
    <p v-if="storedNote" class="text-sm">{{ storedNote }}</p>
  </div>
</template>
