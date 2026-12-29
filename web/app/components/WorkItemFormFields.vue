<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { workItemMessages } from "~/messages/workItems";

/** The fields of `<WorkItemForm>`, as far as the user may fill them in. */
const props = defineProps<{
  workspaceId: string;
  listId: string;
  parentId?: string;
  given?: Partial<NewWorkItem>;
  draftId?: string;
  conversion?: ConversionRequest;
  refusalText?: string;
  sendInTurn?: OpenWorkItem["changeBeside"];
  isLocked?: boolean;
  startsAtTitle?: boolean;
  form: WorkItemForm;
  reloadForm: () => Promise<void>;
  finish: (item: WorkItem) => void;
}>();
defineSlots<{ default?(): unknown }>();
const entered = defineModel<Partial<NewWorkItem>>("entered", { required: true });

const { $api } = useNuxtApp();
const messages = useMessages(workItemMessages);
const { describeApiError } = useApiErrorMessages();

const { content, edits, isEdited, discard } = useRebasedEdit(() =>
  startWorkItem(props.form, props.given),
);
/** `unfitting` is what the user entered for another list and cannot set in this one. It stays for when they go back. */
const { fitting, unfitting } = fitToList(props.form, entered.value);
content.value = applyEdits<NewWorkItem>(content.value, fitting);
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

const formElement = useTemplateRef("formElement");
onMounted(() => {
  if (props.startsAtTitle) formElement.value?.querySelector<HTMLElement>("[name=title]")?.focus();
});

// The inputs then need not ask for the names of what the draft or template refers to.
const { remember } = useWorkItemReferences(props.workspaceId, () => []);
watch(
  () => props.form.items,
  (items) => items.forEach(remember),
  { immediate: true },
);

/** A draft can have a parent too, from another client. */
const parentId = computed(() => props.parentId ?? (props.form.values?.parentId || undefined));
const draftParent = computed(() =>
  props.parentId ? undefined : props.form.items.find(({ id }) => id === parentId.value),
);
const knownPeople = computed(() => {
  const { people, defaultAssignee } = props.form;
  return defaultAssignee ? [...people, defaultAssignee] : people;
});

const { dropStaleReferences } = useNewDescription(props.workspaceId, () => props.listId);

/** Whether the creation is on its way. Nobody types meanwhile, because the answer empties the form. */
const isSending = ref(false);

/** Sends the creation, and leads back to the field that had the focus when that fails. */
async function sendCreation(send: () => Promise<WorkItem>): Promise<WorkItem> {
  const { activeElement } = document;
  isSending.value = true;
  try {
    return await (props.sendInTurn ? props.sendInTurn(send) : send());
  } catch (refusal) {
    isSending.value = false;
    await nextTick();
    if (activeElement instanceof HTMLElement) activeElement.focus();
    throw refusal;
  } finally {
    isSending.value = false;
  }
}

function create(values: WorkItemCreation): Promise<WorkItem> {
  const { workspaceId, conversion, draftId } = props;
  if (!conversion) {
    const params = { path: { workspaceId } };
    const body = { ...values, draftId };
    return unwrap($api.POST("/api/v1/workspaces/{workspaceId}/work-items", { params, body }));
  }
  const { source, conversionKey } = conversion;
  // Without a description, the API would take the text of the comment that the user took out here.
  const body = { ...values, conversionKey, description: values.description ?? "" };
  if (isPassageSource(source)) {
    const { pageId, passage } = source;
    return unwrap(
      $api.POST("/api/v1/workspaces/{workspaceId}/pages/{pageId}/work-items", {
        params: { path: { workspaceId, pageId } },
        body: { ...body, passage },
      }),
    );
  }
  const { commentId } = source;
  if ("pageId" in source) {
    const params = { path: { workspaceId, pageId: source.pageId, commentId } };
    return unwrap(
      $api.POST("/api/v1/workspaces/{workspaceId}/pages/{pageId}/comments/{commentId}/work-items", {
        params,
        body,
      }),
    );
  }
  const params = { path: { workspaceId, itemId: source.itemId, commentId } };
  return unwrap(
    $api.POST(
      "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comments/{commentId}/work-items",
      { params, body },
    ),
  );
}

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  if (props.isLocked) return;
  const description = dropStaleReferences(content.value.description);
  const body = {
    ...toWorkItemCreation(props.listId, props.form, { ...content.value, description }),
    parentId: parentId.value,
  };
  try {
    const item = await sendCreation(() => create(body));
    discard();
    props.finish(item);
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
  // Whoever holds the draft says so, because the form then starts again without it.
  if (isRefusal(error.value, "WORK_ITEM_DRAFT_USED")) return undefined;
  if (props.refusalText !== undefined) return props.refusalText || undefined;
  const { permissionChanged, parentForbidden, parentGone } = messages.value.create;
  if (isRefusal(error.value, "AUTH_FORBIDDEN")) {
    return parentId.value ? parentForbidden : permissionChanged;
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
const estimates = computed(() => ({
  "": messages.value.none,
  ...nameChoices(listEstimates(props.form.estimationScale)),
}));

function nameChoices(choices: readonly { id: string; name: string }[]): Record<string, string> {
  return Object.fromEntries(choices.map(({ id, name }) => [id, name]));
}

function canSet(field: keyof WorkItemValues): boolean {
  return canSetInForm(props.form, field);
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
  const primaryAssigneeId = keepPrimaryAssignee(assignees, content.value.primaryAssigneeId);
  change({ assignees: [...assignees], primaryAssigneeId });
}
</script>

<template>
  <!-- The API validates the fields, so the browser's own messages are turned off. -->
  <form ref="formElement" class="max-w-xl space-y-5" novalidate @submit.prevent="submit">
    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>
    <p v-if="isInputUnfitting" role="status" class="text-sm">{{ messages.create.unfitting }}</p>
    <WorkItemFormDropped :form="form" />
    <p v-if="draftParent" class="text-sm wrap-anywhere">
      {{ messages.list.parent(nameWorkItem(draftParent)) }}
    </p>

    <fieldset :disabled="isSending" class="min-w-0 space-y-5">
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
      <SelectField
        v-if="canSet('estimateId')"
        :model-value="content.estimateId"
        :name="messages.fields.estimateId"
        :options="estimates"
        :error="errors.estimateId"
        @update:model-value="change({ estimateId: $event })"
      />
      <NewWorkItemDescription
        v-if="canSet('description')"
        :model-value="content.description"
        :workspace-id="workspaceId"
        :list-id="listId"
        :error="errors.description"
        :is-disabled="isSending"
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
        :known="knownPeople"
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
    </fieldset>

    <slot />
    <Button
      type="submit"
      class="touch-target aria-disabled:opacity-50"
      :aria-disabled="isSubmitting || isLocked"
    >
      {{ isSubmitting ? messages.create.submitting : messages.create.submit }}
    </Button>
  </form>
</template>
