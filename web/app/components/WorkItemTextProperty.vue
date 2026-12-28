<script setup lang="ts">
import { workItemMessages } from "~/messages/workItems";

/** Edits a text of the open work item. It is saved on Enter in a single line, and when the focus leaves. */
const props = defineProps<{
  openItem: OpenWorkItem;
  field: "title" | "description" | "reviewLink";
}>();
defineSlots<{
  /** Replaces the name and the saved text for whoever may not edit. */
  reading?(): unknown;
}>();

const messages = useMessages(workItemMessages);
const edit = useWorkItemEdit(props.openItem, [props.field]);
const { stored, error } = edit;
const { fields: errors, isExplained } = useWorkItemFieldErrors(error);

const name = computed(() => messages.value.fields[props.field]);
const text = computed({
  get: () => edit.content.value[props.field] ?? "",
  set: (typed) => edit.change({ [props.field]: typed }),
});
const storedLink = computed(() =>
  props.field === "reviewLink" ? stored.value.reviewLink : undefined,
);

function describe(values: WorkItemEdits): string {
  return values[props.field] || messages.value.none;
}
</script>

<template>
  <WorkItemProperty
    :edit="edit"
    :name="name"
    :can-edit="openItem.canEdit(field)"
    :describe="describe"
    :is-explained="isExplained"
  >
    <TextAreaField
      v-if="field === 'description'"
      v-model="text"
      :label="name"
      :name="field"
      :error="errors[field]"
      is-label-hidden
    />
    <TextField
      v-else
      v-model="text"
      :label="name"
      :name="field"
      :type="field === 'reviewLink' ? 'url' : 'text'"
      :hint="field === 'reviewLink' ? messages.reviewLinkHint : undefined"
      :error="errors[field]"
      autocomplete="off"
      @change="edit.commit()"
    />
    <template v-if="$slots.reading" #reading><slot name="reading" /></template>
  </WorkItemProperty>
  <a
    v-if="storedLink"
    :href="storedLink"
    target="_blank"
    rel="noopener noreferrer"
    class="inline-flex touch-target items-center rounded-sm text-sm font-medium underline underline-offset-4"
  >
    {{ messages.details.openLink }}
  </a>
</template>
