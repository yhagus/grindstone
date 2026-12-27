<script setup lang="ts">
import { useDebounceFn } from "@vueuse/core";

import { workItemMessages } from "~/messages/workItems";

/**
 * Edits the assignees of the open work item and the primary one together, because that is one of them. They
 * are saved after a moment without a change.
 */
const props = defineProps<{ workspaceId: string; openItem: OpenWorkItem; item: WorkItem }>();

const messages = useMessages(workItemMessages);
const edit = useWorkItemEdit(props.openItem, ["assignees", "primaryAssigneeId"]);
const { content, stored, error } = edit;
const { fields: errors, isExplained } = useWorkItemFieldErrors(error);
const { people } = useAssignablePeople(props.workspaceId, () => props.item.listId);
const commitSoon = useDebounceFn(edit.commit, SAVING_PAUSE);

const assigned = computed(() => props.item.assignees ?? []);
const names = computed(
  () => new Map([...(people.value ?? []), ...assigned.value].map(({ id, name }) => [id, name])),
);
const canEditAssignees = computed(() => props.openItem.canEdit("assignees"));
const canEditPrimary = computed(
  () => props.openItem.canEdit("primaryAssigneeId") && "primaryAssigneeId" in stored.value,
);

function change(edits: WorkItemEdits): void {
  edit.change(edits);
  void commitSoon();
}

function chooseAssignees(userIds: readonly string[]): void {
  const { primaryAssigneeId } = content.value;
  const losesPrimary = Boolean(primaryAssigneeId) && !userIds.includes(primaryAssigneeId ?? "");
  // Without the right for it, the API explains that the primary one has to stay.
  const canClear = losesPrimary && canEditPrimary.value;
  change({ assignees: userIds.toSorted(), ...(canClear && { primaryAssigneeId: "" }) });
}

function namePerson(userId: string): string {
  return names.value.get(userId) ?? messages.value.unnamed;
}

/** `values` lack the assignees when only the primary one is contested. */
function describe({ assignees, primaryAssigneeId }: WorkItemEdits): string {
  const { primaryOf, nobody } = messages.value;
  if (!assignees) return primaryAssigneeId ? primaryOf(namePerson(primaryAssigneeId)) : nobody;
  const texts = assignees.map((id) =>
    id === primaryAssigneeId ? primaryOf(namePerson(id)) : namePerson(id),
  );
  return texts.join(", ") || nobody;
}
</script>

<template>
  <WorkItemProperty
    :edit="edit"
    :name="messages.fields.assignees"
    :can-edit="canEditAssignees || canEditPrimary"
    :describe="describe"
    :is-explained="isExplained"
  >
    <WorkItemDisclosure
      :name="messages.fields.assignees"
      :value="describe(content)"
      @close="edit.commit()"
    >
      <WorkItemPeopleInput
        :assignees="content.assignees ?? []"
        :primary-id="content.primaryAssigneeId ?? ''"
        :workspace-id="workspaceId"
        :list-id="item.listId"
        :can-edit-assignees="canEditAssignees"
        :can-edit-primary="canEditPrimary"
        :known="assigned"
        :errors="errors"
        @update:assignees="chooseAssignees"
        @update:primary-id="change({ primaryAssigneeId: $event })"
      />
    </WorkItemDisclosure>
  </WorkItemProperty>
</template>
