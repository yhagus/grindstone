<script setup lang="ts">
import { useDebounceFn } from "@vueuse/core";

import { workItemMessages } from "~/messages/workItems";

/** Edits the labels of the open work item. They are saved together after a moment without a change. */
const props = defineProps<{
  openItem: OpenWorkItem;
  /** The labels of the project. Absent when the user may not read them. */
  labels?: readonly ProjectLabel[];
  nameChoice: (id: string) => string;
}>();
/** The API refused a label that the list still offered. */
const emit = defineEmits<{ outdated: [] }>();

const messages = useMessages(workItemMessages);
const edit = useWorkItemEdit(props.openItem, ["labelIds"]);
const { content, error } = edit;
const { fields: errors, isExplained } = useWorkItemFieldErrors(error);
const commitSoon = useDebounceFn(edit.commit, SAVING_PAUSE);

function choose(labelIds: readonly string[]): void {
  edit.change({ labelIds: labelIds.toSorted() });
  void commitSoon();
}

function describe({ labelIds = [] }: WorkItemEdits): string {
  return labelIds.map(props.nameChoice).join(", ") || messages.value.none;
}

watch(isExplained, (isRefused) => {
  if (isRefused) emit("outdated");
});
</script>

<template>
  <WorkItemProperty
    :edit="edit"
    :name="messages.fields.labelIds"
    :can-edit="openItem.canEdit('labelIds')"
    :describe="describe"
    :is-explained="isExplained"
  >
    <WorkItemDisclosure
      :name="messages.fields.labelIds"
      :value="describe(content)"
      @close="edit.commit()"
    >
      <WorkItemLabelsInput
        v-if="labels"
        :model-value="content.labelIds ?? []"
        :labels="labels"
        :error="errors.labelIds"
        @update:model-value="choose"
      />
      <p v-else class="text-muted-foreground">{{ messages.labelsUnavailable }}</p>
    </WorkItemDisclosure>
  </WorkItemProperty>
</template>
