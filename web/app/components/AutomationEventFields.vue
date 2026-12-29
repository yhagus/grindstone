<script setup lang="ts">
import { automationMessages } from "~/messages/automations";

/**
 * Chooses an event of a work item: the one that starts a rule, or one to check rules with. `problems` are the
 * refused members, with an empty text for the whole event. `anyStatus` says what no former status means.
 */
const props = defineProps<{
  workspaceId: string;
  /** Where the statuses on offer are. */
  place: AutomationRulePlace;
  problems?: readonly string[];
  anyStatus: string;
}>();
const event = defineModel<AutomationEvent>({ required: true });

const messages = useMessages(automationMessages);
const { fields, failure, reload } = useWorkItemQueryFields(props.workspaceId);

const kind = computed({
  get: () => event.value.kind,
  set: (chosen) => {
    event.value = { kind: chosen };
  },
});
const field = computed({
  get: () => event.value.field ?? "",
  set: (chosen) => {
    event.value = toEvent({ kind: "field.changed", field: chosen });
  },
});
const fieldOptions = computed<Record<string, string>>(() => {
  const offered = (fields.value ?? []).filter(({ key }) => canStartRule(key));
  return {
    "": messages.value.fields.trigger.chooseField,
    // One that is gone stays in sight until the user chooses another.
    ...(field.value && { [field.value]: field.value }),
    ...Object.fromEntries(offered.map(({ key, name }) => [key, name])),
  };
});

const isIncomplete = computed(() => props.problems?.includes("") ?? false);
const kindError = computed(() =>
  isIncomplete.value && kind.value === "work_item.created"
    ? messages.value.fields.trigger.incomplete["work_item.created"]
    : undefined,
);
const fieldError = computed(() => {
  const { incomplete, fieldRefused } = messages.value.fields.trigger;
  if (props.problems?.includes("field")) return fieldRefused;
  return isIncomplete.value ? incomplete["field.changed"] : undefined;
});
</script>

<template>
  <div class="grid items-start gap-4 sm:grid-cols-3">
    <SelectField
      v-model="kind"
      :name="messages.fields.trigger.kind"
      :options="messages.fields.trigger.kinds"
      :error="kindError"
    />
    <AutomationStatusFields
      v-if="kind === 'status.entered'"
      v-model="event"
      :workspace-id="workspaceId"
      :place="place"
      :problems="problems ?? []"
      :any-status="anyStatus"
    />
    <template v-else-if="kind === 'field.changed'">
      <LoadFailure v-if="failure" :error="failure" @retry="reload" />
      <SelectField
        v-else
        v-model="field"
        :name="messages.fields.trigger.field"
        :options="fieldOptions"
        :error="fieldError"
      />
    </template>
  </div>
</template>
