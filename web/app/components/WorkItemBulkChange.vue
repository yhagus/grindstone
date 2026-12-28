<script setup lang="ts">
import { X } from "@lucide/vue";

import { workItemEditMessages } from "~/messages/workItemEdits";

/**
 * Edits one change of `<WorkItemBulkEdit>`: what to do with the property, and the value for that. It offers
 * what fits `items`, and names those that the user may not change. The property stays the same.
 */
const props = defineProps<{
  workspaceId: string;
  /** Where the work items are. It decides what is on offer when this appears. */
  place: QueryPlace;
  items: readonly WorkItem[];
  name: string;
  /** Absent for a standard property. */
  custom?: CustomField;
  /** Whether the user tried it without a value. */
  isMissing: boolean;
}>();
const change = defineModel<BulkChange>({ required: true });
const emit = defineEmits<{ drop: [] }>();

const messages = useMessages(workItemEditMessages);
const { canEditProperty } = useWorkItemContext();
const titleId = useId();

const { property } = change.value;
const isPeople = property === "assignees" || property === "primary_assignee";
const holdsMany = property === "assignees" || property === "labels";
const field = STANDARD_QUERY_FIELDS.find(({ key }) => key === property);
const offered =
  field?.kind === "choice"
    ? useQueryFieldChoices(props.workspaceId, props.place, field)
    : undefined;
const people = isPeople
  ? useAssignablePeople(props.workspaceId, () => props.place.listId)
  : undefined;

const choiceFailure = computed(() => offered?.failure.value ?? people?.failure.value);
const choices = computed((): Record<string, string> | undefined => {
  if (people) {
    if (!people.people.value) return undefined;
    // Somebody who is assigned can have left since, and can still be taken away.
    const assigned = props.items.flatMap(({ assignees = [] }) => assignees);
    return people.nameOptions(
      assigned.map(({ id }) => id),
      assigned,
    );
  }
  const all = offered?.options.value;
  if (!all || property !== "status") return all;
  const reachable = new Set(
    props.items.flatMap(({ transitions }) => transitions.map(({ toStatusId }) => toStatusId)),
  );
  return Object.fromEntries(Object.entries(all).filter(([id]) => reachable.has(id)));
});

const modes = computed(() => {
  const { modes: names, replaceAll } = messages.value;
  const own = listBulkModes(property);
  return Object.fromEntries(
    own.map((mode) => [mode, mode === "set" && holdsMany ? replaceAll : names[mode]]),
  );
});
const mode = computed<string>({
  get: () => change.value.mode,
  set(chosen) {
    const known = listBulkModes(property).find((one) => one === chosen);
    if (known) change.value = { ...change.value, mode: known };
  },
});
const value = computed<CustomFieldValue>({
  get: () => change.value.value,
  set: (entered) => {
    change.value = { ...change.value, value: entered };
  },
});
const text = computed({
  get: () => (typeof value.value === "string" ? value.value : ""),
  set: (entered) => {
    value.value = entered || null;
  },
});
const ids = computed({
  get: (): readonly string[] => listValueIds(value.value),
  set: (chosen) => {
    value.value = [...chosen];
  },
});

const error = computed(() => (props.isMissing ? messages.value.missingValue : undefined));
const note = computed(() => {
  const { notEditable, notReachable } = messages.value;
  if (property === "status" && text.value) {
    const unfit = listWithoutTransition(props.items, text.value);
    return unfit.length > 0 ? notReachable(nameKeys(unfit)) : undefined;
  }
  const unfit = props.items.filter((item) => !isEditableInBulk(item, property, canEditProperty));
  return unfit.length > 0 ? notEditable(nameKeys(unfit)) : undefined;
});

function nameKeys(items: readonly WorkItem[]): string {
  return items.map(({ key }) => key).join(", ");
}
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-3 rounded-lg border p-3">
    <div class="flex items-center justify-between gap-2">
      <h3 :id="titleId" class="text-sm font-semibold wrap-anywhere">{{ name }}</h3>
      <Button
        type="button"
        variant="ghost"
        size="icon-sm"
        class="touch-target"
        :aria-label="messages.drop(name)"
        :title="messages.drop(name)"
        @click="emit('drop')"
      >
        <X aria-hidden="true" />
      </Button>
    </div>
    <SelectField
      v-if="Object.keys(modes).length > 1"
      v-model="mode"
      :name="messages.mode(name)"
      :options="modes"
    />
    <template v-if="change.mode !== 'clear'">
      <CustomFieldInput v-if="custom" v-model="value" :field="custom" :error="error" />
      <TextField
        v-else-if="field?.kind === 'date'"
        v-model="text"
        type="date"
        :label="name"
        :name="property"
        :error="error"
      />
      <LoadFailure
        v-else-if="choiceFailure"
        :error="choiceFailure"
        @retry="(offered ?? people)?.reload()"
      />
      <p v-else-if="!choices" role="status" class="text-sm text-muted-foreground">
        {{ messages.loadingChoices }}
      </p>
      <p v-else-if="Object.keys(choices).length === 0" class="text-sm">{{ messages.noChoices }}</p>
      <CheckboxGroup
        v-else-if="holdsMany"
        v-model="ids"
        :name="name"
        :options="choices"
        :error="error"
      />
      <SelectField
        v-else
        v-model="text"
        :name="name"
        :options="{ '': messages.chooseValue, ...choices }"
        :error="error"
      />
    </template>
    <p v-if="note" class="text-sm wrap-anywhere text-muted-foreground">{{ note }}</p>
  </section>
</template>
