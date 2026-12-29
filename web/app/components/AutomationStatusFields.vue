<script setup lang="ts">
import { automationMessages } from "~/messages/automations";

/** The statuses of `<AutomationEventFields>`: the one that a work item enters, and the one it comes from. */
const props = defineProps<{
  workspaceId: string;
  place: AutomationRulePlace;
  problems: readonly string[];
  anyStatus: string;
}>();
const event = defineModel<AutomationEvent>({ required: true });

const messages = useMessages(automationMessages);
const { statuses, failure, reload } = useAutomationStatuses(props.workspaceId, props.place);

function replaceStatus(status: Pick<AutomationEvent, "toStatusId" | "fromStatusId">): void {
  event.value = toEvent({ ...event.value, ...status });
}
const toStatusId = computed({
  get: () => event.value.toStatusId ?? "",
  set: (id) => replaceStatus({ toStatusId: id }),
});
const fromStatusId = computed({
  get: () => event.value.fromStatusId ?? "",
  set: (id) => replaceStatus({ fromStatusId: id }),
});

/** A chosen status that is gone stays in sight, so that the user can tell that it was one. */
function listOptions(chosenId: string, none: string): Record<string, string> {
  const { unknownStatus } = messages.value.fields.trigger;
  return { "": none, ...(chosenId && { [chosenId]: unknownStatus }), ...statuses.value };
}

const toStatusError = computed(() => {
  const { incomplete, statusGone } = messages.value.fields.trigger;
  if (props.problems.includes("toStatusId")) return statusGone;
  return props.problems.includes("") ? incomplete["status.entered"] : undefined;
});
const fromStatusError = computed(() =>
  props.problems.includes("fromStatusId") ? messages.value.fields.trigger.statusGone : undefined,
);
const noStatuses = computed(() =>
  statuses.value && Object.keys(statuses.value).length === 0
    ? messages.value.fields.trigger.noStatuses
    : undefined,
);
</script>

<template>
  <LoadFailure v-if="failure" :error="failure" @retry="reload" />
  <p v-else-if="!statuses" role="status" class="text-sm text-muted-foreground">
    {{ messages.fields.trigger.loadingStatuses }}
  </p>
  <template v-else>
    <SelectField
      v-model="toStatusId"
      :name="messages.fields.trigger.toStatus"
      :options="listOptions(toStatusId, messages.fields.trigger.chooseStatus)"
      :hint="noStatuses"
      :error="toStatusError"
    />
    <SelectField
      v-model="fromStatusId"
      :name="messages.fields.trigger.fromStatus"
      :options="listOptions(fromStatusId, anyStatus)"
      :error="fromStatusError"
    />
  </template>
</template>
