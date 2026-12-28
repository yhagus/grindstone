<script setup lang="ts">
import { workItemMessages } from "~/messages/workItems";

/** Edits the type, the priority or the estimate of the open work item. A choice is saved at once. */
const props = defineProps<{
  openItem: OpenWorkItem;
  field: "typeId" | "priorityId" | "estimateId";
  offered: readonly { id: string; name: string }[];
  /** Also names what is no longer offered. */
  nameChoice: (id: string) => string;
  hint?: string;
}>();
/** The API refused a choice that the list still offered. */
const emit = defineEmits<{ outdated: [] }>();

const messages = useMessages(workItemMessages);
const edit = useWorkItemEdit(props.openItem, [props.field]);
const { content, stored, error } = edit;
const { fields: errors, isExplained } = useWorkItemFieldErrors(error);

const name = computed(() => messages.value.fields[props.field]);
const chosenId = computed({
  get: () => content.value[props.field] ?? "",
  set: (id) => {
    edit.change({ [props.field]: id });
    void edit.commit();
  },
});
const options = computed<Record<string, string>>(() => {
  const storedId = stored.value[props.field] ?? "";
  // The work item keeps a type that its project no longer offers. Everything else can be taken away.
  const isNoneOffered = props.field !== "typeId" || storedId === "";
  return {
    ...(isNoneOffered && { "": messages.value.none }),
    ...(storedId && { [storedId]: describe(stored.value) }),
    ...Object.fromEntries(props.offered.map(({ id, name: text }) => [id, text])),
  };
});

function describe(values: WorkItemEdits): string {
  const id = values[props.field];
  return id ? props.nameChoice(id) : messages.value.none;
}

watch(isExplained, (isRefused) => {
  if (isRefused) emit("outdated");
});
</script>

<template>
  <WorkItemProperty
    :edit="edit"
    :name="name"
    :can-edit="openItem.canEdit(field)"
    :describe="describe"
    :is-explained="isExplained"
  >
    <SelectField
      v-model="chosenId"
      :name="name"
      :options="options"
      :hint="hint"
      :error="errors[field]"
    />
  </WorkItemProperty>
</template>
