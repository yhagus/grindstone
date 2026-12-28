<script setup lang="ts">
import type { components } from "~/generated/api";
import { customFieldMessages } from "~/messages/customFields";
import { workItemMessages } from "~/messages/workItems";

/**
 * The editor of the details for one property, on its own. `property` is the key by which views and grants name
 * it, and stays the same.
 */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  openItem: OpenWorkItem;
  item: WorkItem;
  property: string;
  attempt?: StatusAttempt;
}>();

const itemTexts = useMessages(workItemMessages);

const fieldTexts = useMessages(customFieldMessages);
const isCustom = props.property !== "title" && !isListedProperty(props.property);

const choices = ["type", "priority", "estimate", "labels"].includes(props.property)
  ? useWorkItemChoices(props.workspace.id, () => props.item)
  : undefined;
/** The work item knows the label itself, for whoever may not read the scale of the project. */
function nameEstimate(id: string): string {
  const { estimateId, estimateLabel } = props.item;
  return (id === estimateId && estimateLabel) || (choices?.nameChoice(id) ?? "");
}

const customFields = isCustom
  ? useWorkItemCustomFields(props.workspace.id, () => props.item)
  : undefined;
const customField = computed(() =>
  customFields?.fields.value?.find(({ field }) => field.key === props.property),
);
const customFieldFailure = computed(() => customFields?.failure.value);
</script>

<template>
  <WorkItemStatusProperty
    v-if="property === 'status'"
    :workspace-id="workspace.id"
    :open-item="openItem"
    :item="item"
    :attempt="attempt"
  />
  <WorkItemLabelsProperty
    v-else-if="property === 'labels' && choices"
    :open-item="openItem"
    :labels="choices.offered.value?.labels"
    :name-choice="choices.nameChoice"
    @outdated="choices.reload"
  />
  <WorkItemChoiceProperty
    v-else-if="property === 'estimate' && choices"
    field="estimateId"
    :open-item="openItem"
    :offered="listEstimates(choices.offered.value?.estimationScale)"
    :name-choice="nameEstimate"
    :hint="choices.areChoicesUnavailable.value ? itemTexts.estimatesUnavailable : undefined"
    @outdated="choices.reload"
  />
  <WorkItemChoiceProperty
    v-else-if="choices"
    :field="property === 'type' ? 'typeId' : 'priorityId'"
    :open-item="openItem"
    :offered="property === 'type' ? (choices.offered.value?.types ?? []) : choices.priorities.value"
    :name-choice="choices.nameChoice"
    @outdated="choices.reload"
  />
  <WorkItemPeopleProperty
    v-else-if="property === 'assignees' || property === 'primary_assignee'"
    :workspace-id="workspace.id"
    :open-item="openItem"
    :item="item"
  />
  <WorkItemDatesProperty
    v-else-if="property === 'start_date' || property === 'due_date'"
    :open-item="openItem"
  />
  <WorkItemTextProperty
    v-else-if="property === 'review_link' || property === 'title'"
    :field="property === 'title' ? 'title' : 'reviewLink'"
    :open-item="openItem"
  />
  <WorkItemCustomFieldProperty
    v-else-if="customField"
    :workspace="workspace"
    :open-item="openItem"
    :list-id="item.listId"
    :custom-field="customField"
    @outdated="customFields?.reload"
  />
  <LoadFailure
    v-else-if="customFieldFailure"
    :error="customFieldFailure"
    @retry="customFields?.reload"
  />
  <p v-else role="status" class="text-muted-foreground">{{ fieldTexts.value.loading }}</p>
</template>
