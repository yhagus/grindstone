<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { workItemMessages } from "~/messages/workItems";

/** The fields of `<WorkItemForm>`, as far as the user may fill them in. */
const props = defineProps<{
  workspaceId: string;
  listId: string;
  parentId?: string;
  sendInTurn?: OpenWorkItem["changeBeside"];
  form: WorkItemForm;
  reloadForm: () => Promise<void>;
}>();
const emit = defineEmits<{ created: [item: WorkItem]; edited: [isEdited: boolean] }>();
const entered = defineModel<Partial<NewWorkItem>>("entered", { required: true });

const { $api } = useNuxtApp();
const messages = useMessages(workItemMessages);
const { describeApiError } = useApiErrorMessages();

const { content, edits, isEdited, discard } = useRebasedEdit(() => startWorkItem(props.form));
/** What the user entered for another list and cannot set in this one. It stays for when they go back. */
const unfitting = keepFields(entered.value, (field) => !fitsList(field));
content.value = applyEdits<NewWorkItem>(content.value, keepFields(entered.value, fitsList));
watch(
  edits,
  (current) => {
    entered.value = { ...unfitting, ...current };
  },
  // Whoever hears of the creation finds the state after it.
  { flush: "sync" },
);
/** Another workflow has statuses of its own, so to lose the choice of one surprises nobody. */
const isInputUnfitting = Object.keys(unfitting).some((field) => field !== "statusId");
reportUnsavedEdits(isEdited);
watch(isEdited, (current) => emit("edited", current), { immediate: true });

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  const params = { path: { workspaceId: props.workspaceId } };
  const body = {
    ...toWorkItemCreation(props.listId, props.form, content.value),
    parentId: props.parentId,
  };
  const send = () =>
    unwrap($api.POST("/api/v1/workspaces/{workspaceId}/work-items", { params, body }));
  try {
    const item = await (props.sendInTurn ? props.sendInTurn(send) : send());
    discard();
    emit("created", item);
  } catch (refusal) {
    // What the form offers, or what the user may set, can have changed.
    if (isVerdict(refusal)) await props.reloadForm();
    throw refusal;
  }
});
const {
  fields: errors,
  isExplained,
  customFieldKeys,
  explainCustomField,
} = useWorkItemFieldErrors(error, () => content.value);
const problem = computed(() => {
  if (!error.value) return undefined;
  const { permissionChanged, parentForbidden, parentGone } = messages.value.create;
  if (isRefusal(error.value, "AUTH_FORBIDDEN")) {
    return props.parentId ? parentForbidden : permissionChanged;
  }
  if (rejectedFields(error.value).includes("parentId")) return parentGone;
  const isExplainedBeside = isExplained.value || customFieldKeys.value.length > 0;
  return describeMissingFields() ?? (isExplainedBeside ? undefined : describeApiError(error.value));
});

const customFields = computed(() =>
  props.form.fields.map(toFormField).filter(({ field }) => canSet(toCustomFieldPath(field.key))),
);

/** The list can require custom fields that the user may not fill in, or not even view. */
function describeMissingFields(): string | undefined {
  const { requiredFields, hiddenFields } = messages.value.create;
  const isAnyHidden =
    rejectedFields(error.value).includes("customFields") ||
    customFieldKeys.value.some((key) => !props.form.fields.some(({ field }) => field.key === key));
  if (isAnyHidden) return hiddenFields;
  const missing = props.form.fields.filter(
    ({ field }) =>
      customFieldKeys.value.includes(field.key) && !canSet(toCustomFieldPath(field.key)),
  );
  if (missing.length === 0) return undefined;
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
  return editable.includes(toWorkItemFieldKey(field));
}

/** Whether something entered for another list of the project can be set in this one too. */
function fitsList(field: keyof NewWorkItem): boolean {
  if (field === "title" || field === "typeId") return true;
  if (field === "statusId") {
    return props.form.statuses.some(({ id }) => id === entered.value.statusId);
  }
  return canSet(field);
}

function change(changes: Partial<Pick<NewWorkItem, StandardWorkItemField | "statusId">>): void {
  content.value = { ...content.value, ...changes };
}

function changeCustomField({ key }: CustomField, value: CustomFieldValue): void {
  content.value = { ...content.value, [toCustomFieldPath(key)]: value };
}

function readCustomValue({ key }: CustomField): CustomFieldValue {
  return content.value[toCustomFieldPath(key)] ?? null;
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
    <p v-if="isInputUnfitting" role="status" class="text-sm">{{ messages.create.unfitting }}</p>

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
      :known="form.defaultAssignee && [form.defaultAssignee]"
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
    <DescribedFieldInput
      v-for="{ field, isRequired } in customFields"
      :key="field.id"
      :model-value="readCustomValue(field)"
      :field="field"
      :is-required="isRequired"
      :list-id="listId"
      :error="explainCustomField(field)"
      @update:model-value="changeCustomField(field, $event)"
    />

    <Button
      type="submit"
      class="touch-target aria-disabled:opacity-50"
      :aria-disabled="isSubmitting"
    >
      {{ isSubmitting ? messages.create.submitting : messages.create.submit }}
    </Button>
  </form>
</template>
