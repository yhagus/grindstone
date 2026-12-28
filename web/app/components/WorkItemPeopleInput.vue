<script setup lang="ts">
import { workItemMessages } from "~/messages/workItems";

/**
 * Chooses the assignees of a work item in the list and which of them is the primary one. Without a list, it
 * offers every member of the workspace. Each part is offered only with the right to edit it. `known` has the names of those who are assigned already.
 */
const props = defineProps<{
  workspaceId: string;
  listId?: string;
  canEditAssignees: boolean;
  canEditPrimary: boolean;
  known?: readonly { id: string; name: string }[];
  /** What is wrong with each part. */
  errors: { assignees?: string; primaryAssigneeId?: string };
}>();
const assignees = defineModel<readonly string[]>("assignees", { required: true });
const primaryId = defineModel<string>("primaryId", { required: true });

const messages = useMessages(workItemMessages);
const { people, failure, reload, nameOptions } = useAssignablePeople(
  props.workspaceId,
  () => props.listId,
);

const options = computed(() => nameOptions(assignees.value, props.known));
/** The API names the assignees when the primary one is none of them. */
const primaryError = computed(
  () =>
    props.errors.primaryAssigneeId ?? (props.canEditAssignees ? undefined : props.errors.assignees),
);
const primaryOptions = computed<Record<string, string>>(() => ({
  "": messages.value.nobody,
  ...Object.fromEntries(assignees.value.map((id) => [id, options.value[id] ?? id])),
}));

watch(
  () => props.errors.assignees,
  (error) => {
    // Somebody on offer can have lost access since.
    if (error) void reload();
  },
);
</script>

<template>
  <LoadFailure v-if="failure" :error="failure" @retry="reload" />
  <p v-else-if="!people" role="status" class="text-sm text-muted-foreground">
    {{ messages.loadingPeople }}
  </p>
  <div v-else class="space-y-4">
    <CheckboxGroup
      v-if="canEditAssignees"
      v-model="assignees"
      :name="messages.fields.assignees"
      :options="options"
      :error="errors.assignees"
    />
    <SelectField
      v-if="canEditPrimary && assignees.length > 0"
      v-model="primaryId"
      :name="messages.fields.primaryAssigneeId"
      :options="primaryOptions"
      :error="primaryError"
    />
  </div>
</template>
