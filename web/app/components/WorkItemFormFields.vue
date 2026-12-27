<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { workItemMessages } from "~/messages/workItems";

/** The fields of `<WorkItemForm>`, as far as the user may fill them in. */
const props = defineProps<{
  workspaceId: string;
  listId: string;
  form: WorkItemForm;
  reloadForm: () => Promise<void>;
}>();
const emit = defineEmits<{ created: [item: WorkItem]; edited: [isEdited: boolean] }>();

const { $api } = useNuxtApp();
const messages = useMessages(workItemMessages);
const { describeApiError } = useApiErrorMessages();

const { content, isEdited, discard } = useRebasedEdit(() => startWorkItem(props.form));
reportUnsavedEdits(isEdited);
watch(isEdited, (current) => emit("edited", current), { immediate: true });

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  const params = { path: { workspaceId: props.workspaceId } };
  const body = toWorkItemCreation(props.listId, props.form, content.value);
  try {
    const item = await unwrap(
      $api.POST("/api/v1/workspaces/{workspaceId}/work-items", { params, body }),
    );
    discard();
    emit("created", item);
  } catch (refusal) {
    // What the form offers, or what the user may set, can have changed.
    if (isVerdict(refusal)) await props.reloadForm();
    throw refusal;
  }
});
const { fields: errors, isExplained } = useWorkItemFieldErrors(error);
const problem = computed(() => {
  if (!error.value) return undefined;
  if (isRefusal(error.value, "AUTH_FORBIDDEN")) return messages.value.create.permissionChanged;
  return describeMissingFields() ?? (isExplained.value ? undefined : describeApiError(error.value));
});

/** The list can require custom fields that this form does not offer. */
function describeMissingFields(): string | undefined {
  const keys = rejectedFields(error.value)
    .filter((path) => path.split(".")[0] === "customFields")
    .map((path) => path.split(".")[1]);
  if (keys.length === 0) return undefined;
  const missing = props.form.fields.filter(({ field }) => keys.includes(field.key));
  const { requiredFields, hiddenFields } = messages.value.create;
  if (missing.length === 0) return hiddenFields;
  return requiredFields(missing.map(({ field }) => field.name).join(", "));
}

const statuses = computed(() => nameChoices(props.form.statuses));
const types = computed(() => nameChoices(props.form.types));
const priorities = computed(() => ({
  "": messages.value.none,
  ...nameChoices(props.form.priorities),
}));

function nameChoices(choices: readonly { id: string; name: string }[]): Record<string, string> {
  return Object.fromEntries(choices.map(({ id, name }) => [id, name]));
}

function canSet(field: keyof WorkItemValues): boolean {
  const editable: readonly WorkItemFieldKey[] = props.form.editableFields;
  return editable.includes(WORK_ITEM_FIELD_KEYS[field]);
}

function change(edits: Partial<NewWorkItem>): void {
  content.value = { ...content.value, ...edits };
}

function chooseAssignees(assignees: readonly string[]): void {
  const { primaryAssigneeId } = content.value;
  const staysPrimary = assignees.includes(primaryAssigneeId);
  change({
    assignees: [...assignees],
    primaryAssigneeId: staysPrimary ? primaryAssigneeId : "",
  });
}
</script>

<template>
  <!-- The API validates the fields, so the browser's own messages are turned off. -->
  <form class="max-w-xl space-y-5" novalidate @submit.prevent="submit">
    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>

    <TextField
      :model-value="content.title"
      :label="messages.fields.title"
      name="title"
      autocomplete="off"
      :error="errors.title"
      @update:model-value="change({ title: $event })"
    />
    <SelectField
      :model-value="content.statusId"
      :name="messages.fields.status"
      :options="statuses"
      :hint="messages.create.statusHint"
      :error="errors.statusId"
      @update:model-value="change({ statusId: $event })"
    />
    <SelectField
      v-if="form.types.length > 0"
      :model-value="content.typeId"
      :name="messages.fields.typeId"
      :options="types"
      :error="errors.typeId"
      @update:model-value="change({ typeId: $event })"
    />
    <p v-else class="text-sm text-muted-foreground">{{ messages.create.noTypes }}</p>
    <SelectField
      v-if="canSet('priorityId')"
      :model-value="content.priorityId"
      :name="messages.fields.priorityId"
      :options="priorities"
      :error="errors.priorityId"
      @update:model-value="change({ priorityId: $event })"
    />
    <TextAreaField
      v-if="canSet('description')"
      :model-value="content.description"
      :label="messages.fields.description"
      name="description"
      :error="errors.description"
      @update:model-value="change({ description: $event })"
    />
    <WorkItemPeopleInput
      v-if="canSet('assignees')"
      :assignees="content.assignees"
      :primary-id="content.primaryAssigneeId"
      :workspace-id="workspaceId"
      :list-id="listId"
      can-edit-assignees
      :can-edit-primary="canSet('primaryAssigneeId')"
      :errors="errors"
      @update:assignees="chooseAssignees"
      @update:primary-id="change({ primaryAssigneeId: $event })"
    />
    <div class="grid items-start gap-5 sm:grid-cols-2">
      <TextField
        v-if="canSet('startDate')"
        :model-value="content.startDate"
        :label="messages.fields.startDate"
        name="startDate"
        type="date"
        :error="errors.startDate"
        @update:model-value="change({ startDate: $event })"
      />
      <TextField
        v-if="canSet('dueDate')"
        :model-value="content.dueDate"
        :label="messages.fields.dueDate"
        name="dueDate"
        type="date"
        :error="errors.dueDate"
        @update:model-value="change({ dueDate: $event })"
      />
    </div>
    <WorkItemLabelsInput
      v-if="canSet('labelIds')"
      :model-value="content.labelIds"
      :labels="form.labels"
      :error="errors.labelIds"
      @update:model-value="change({ labelIds: [...$event] })"
    />
    <TextField
      v-if="canSet('reviewLink')"
      :model-value="content.reviewLink"
      :label="messages.fields.reviewLink"
      name="reviewLink"
      type="url"
      autocomplete="off"
      :hint="messages.reviewLinkHint"
      :error="errors.reviewLink"
      @update:model-value="change({ reviewLink: $event })"
    />
    <!-- The custom fields in `form.fields` belong here, each in a <CustomFieldInput> with `listId`, once
         the API stores their values (#57). `toWorkItemCreation()` has to send them then. -->

    <Button
      type="submit"
      class="touch-target aria-disabled:opacity-50"
      :aria-disabled="isSubmitting"
    >
      {{ isSubmitting ? messages.create.submitting : messages.create.submit }}
    </Button>
  </form>
</template>
