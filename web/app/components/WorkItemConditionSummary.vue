<script setup lang="ts">
import { workItemFilterMessages } from "~/messages/workItemFilters";

/**
 * One condition of a `<WorkItemFilterSummary>`. Without a `field`, it is about one that is gone. The names of its
 * values are left out until they are loaded.
 */
const props = defineProps<{
  workspaceId: string;
  place: QueryPlace;
  condition: FilterCondition;
  field?: NamedQueryField;
}>();

const messages = useMessages(workItemFilterMessages);
const { formatCalendarDate, formatDateTime } = useDates();
const isChosen = props.field?.kind === "choice" || props.field?.kind === "person";
const choices =
  props.field && isChosen
    ? useQueryFieldChoices(props.workspaceId, props.place, props.field)
    : undefined;
/** Whether the condition has values whose names are not loaded. */
const lacksNames = computed(
  () =>
    choices !== undefined &&
    !choices.options.value &&
    props.condition.operands.some(({ text }) => text !== undefined),
);
const { nameReference } = useWorkItemReferences(props.workspaceId, () =>
  props.field?.kind === "work_item"
    ? props.condition.operands.flatMap(({ text }) => text ?? [])
    : [],
);

function describePeriod({ unit, offset = 0 }: RelativeDate): string {
  const { periods } = messages.value;
  const named: Record<string, string> = periods;
  const direction = offset < 0 ? "ago" : "ahead";
  return (
    named[`${unit}:${offset}`] ??
    `${Math.abs(offset)} ${periods[`${unit}:${direction}`].toLocaleLowerCase()}`
  );
}

function describeOperand({ text = "", boolean, me, relativeDate }: ConditionOperand): string {
  const { yes, no, me: meText, unknownValue } = messages.value;
  if (relativeDate) return describePeriod(relativeDate);
  if (boolean !== undefined) return boolean ? yes : no;
  if (me) return meText;
  switch (props.field?.kind) {
    case "choice":
    case "person":
      return choices?.options.value?.[text] ?? unknownValue;
    case "work_item":
      return nameReference(text);
    case "date":
      return formatCalendarDate(text);
    case "moment":
      return text.includes("T") ? formatDateTime(text) : formatCalendarDate(text);
    default:
      return text;
  }
}

const description = computed(() => {
  const { field, condition } = props;
  const name = field?.name ?? messages.value.unavailableField(condition.field);
  const values = lacksNames.value ? "…" : condition.operands.map(describeOperand).join(", ");
  return [name, messages.value.operators[condition.operator], values].filter(Boolean).join(" ");
});
</script>

<template>
  <div class="space-y-2">
    <p>{{ description }}</p>
    <LoadFailure
      v-if="lacksNames && choices?.failure.value"
      :error="choices.failure.value"
      @retry="choices.reload"
    />
  </div>
</template>
