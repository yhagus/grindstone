<script setup lang="ts">
import type { components } from "~/generated/api";
import { workItemMessages } from "~/messages/workItems";

/** What this says about the thing that keeps the values, such as a template. */
interface ValueTexts {
  values: string;
  valuesHint: string;
  /** The choice that leaves a field out. */
  unset: string;
  statusHint: string;
  addField: string;
  addFieldHint: string;
  chooseField: string;
  leaveOut: (field: string) => string;
}

/**
 * The values that new work items start with, with the inputs of the form for one. An input without a
 * choice leaves its field out of `values`. `refusal` is why the API refused the form last. Where the
 * work items appear decides what is on offer: in `list`, somewhere in `project`, or anywhere without both.
 */
const props = defineProps<{
  values: Partial<NewWorkItem>;
  texts: ValueTexts;
  refusal: unknown;
  workspace: components["schemas"]["v1WorkspaceView"];
  project?: { id: string; settings: ProjectWorkItemSettings };
  /** With what the user may set there. */
  list?: { id: string; form: WorkItemForm };
}>();
const emit = defineEmits<{ change: [values: Partial<NewWorkItem>] }>();

/** The choice of a field that is left out. An empty one can mean "none". */
const UNSET = "unset";

const itemTexts = useMessages(workItemMessages);
const { entries: everyType } = useWorkItemTypes(props.workspace.id);
const { entries: priorities } = useWorkItemPriorities(props.workspace.id);
const { entries: definitions } = useCustomFields(props.workspace.id);
const { canRead: canReadWorkflows } = useWorkflowReading(() => props.workspace);
const { workflows } = useWorkflowList(
  props.workspace.id,
  computed(() => !props.list && canReadWorkflows.value),
);

const {
  fields: valueErrors,
  customFieldKeys,
  explainCustomField,
} = useWorkItemFieldErrors(
  computed(() => props.refusal),
  () => props.values,
  "values.",
);

const types = computed(() => {
  if (props.list) return props.list.form.types;
  if (!props.project) return everyType.value ?? [];
  return props.project.settings.types.filter(({ isAvailable }) => isAvailable);
});
const statuses = computed(() => {
  if (props.list) return props.list.form.statuses;
  return (workflows.value ?? []).flatMap((workflow) =>
    listInitialStatuses(workflow).map(({ id, name }) => ({
      id,
      name: `${workflow.name}: ${name}`,
    })),
  );
});
const labels = computed(() => props.list?.form.labels ?? props.project?.settings.labels);
/** Not everybody who uses the values could view the same work items, so the API takes none. */
const possibleFields = computed(() =>
  (definitions.value ?? []).filter(({ type }) => type !== "work_items"),
);
/** The fields without which the list takes no work item, and for which it has no default. */
const requiredKeys = computed(() =>
  (props.list?.form.fields ?? [])
    .map(toFormField)
    .filter(({ isRequired, defaultValue }) => isRequired && defaultValue === null)
    .map(({ field }) => field.key),
);
const customFields = computed(() =>
  possibleFields.value.filter(({ key }) => {
    const field = toCustomFieldPath(key);
    return field in props.values || (requiredKeys.value.includes(key) && canSet(field));
  }),
);
const estimates = computed(() => {
  const scale = props.list
    ? props.list.form.estimationScale
    : props.project?.settings.estimationScale;
  return listEstimates(scale);
});
/** The values can still have an estimate from before the project stopped estimating. */
const hasEstimate = computed(
  () => estimates.value.length > 0 || props.values.estimateId !== undefined,
);
const addableFields = computed<Record<string, string>>(() => {
  const others = possibleFields.value.filter(
    (field) => !customFields.value.includes(field) && canSet(toCustomFieldPath(field.key)),
  );
  const names = others.map(({ key, name }) => [key, name]);
  return { "": props.texts.chooseField, ...Object.fromEntries(names) };
});

/** Whether the user can fill in the field here. */
function canSet(field: keyof WorkItemValues): boolean {
  return !props.list || canSetInForm(props.list.form, field);
}

/** Whether the field has an input. Whoever may not set one can still take its value out. */
function isShown(field: keyof WorkItemValues): boolean {
  return canSet(field) || field in props.values;
}

/** A field that holds one choice. */
type ChoiceField = "statusId" | "typeId" | "priorityId" | "estimateId";

/** What a drop-down list offers for `field`, also a former choice that is not on offer any more. */
function nameChoices(
  field: ChoiceField,
  choices: readonly { id: string; name: string }[],
): Record<string, string> {
  const chosen = props.values[field];
  const isMissing = Boolean(chosen) && !choices.some(({ id }) => id === chosen);
  return {
    [UNSET]: props.texts.unset,
    ...(field === "priorityId" || field === "estimateId" ? { "": itemTexts.value.none } : {}),
    ...Object.fromEntries(choices.map(({ id, name }) => [id, name])),
    ...(isMissing && chosen ? { [chosen]: itemTexts.value.unnamed } : {}),
  };
}

function setValues(changes: Partial<NewWorkItem>): void {
  emit("change", { ...props.values, ...changes });
}

function leaveOut(...fields: (keyof NewWorkItem)[]): void {
  emit(
    "change",
    keepFields(props.values, (field) => !fields.includes(field)),
  );
}

function choose(field: ChoiceField, chosen: string): void {
  if (chosen === UNSET) leaveOut(field);
  else setValues({ [field]: chosen });
}

function write(
  field: "title" | "description" | "startDate" | "dueDate" | "reviewLink",
  text: string,
): void {
  if (text === "") leaveOut(field);
  else setValues({ [field]: text });
}

function chooseLabels(labelIds: readonly string[]): void {
  if (labelIds.length === 0) leaveOut("labelIds");
  else setValues({ labelIds: [...labelIds] });
}

function chooseAssignees(assignees: readonly string[]): void {
  const primaryAssigneeId = keepPrimaryAssignee(assignees, props.values.primaryAssigneeId);
  const others = keepFields(
    props.values,
    (field) => field !== "assignees" && field !== "primaryAssigneeId",
  );
  if (assignees.length === 0) return emit("change", others);
  emit("change", {
    ...others,
    assignees: [...assignees],
    ...(primaryAssigneeId ? { primaryAssigneeId } : {}),
  });
}

function choosePrimary(primaryAssigneeId: string): void {
  if (primaryAssigneeId) setValues({ primaryAssigneeId });
  else leaveOut("primaryAssigneeId");
}

function addField(key: string): void {
  if (key) setValues({ [toCustomFieldPath(key)]: null });
}
</script>

<template>
  <fieldset class="min-w-0 space-y-5 rounded-md border p-4">
    <legend class="px-1 text-sm font-semibold">{{ texts.values }}</legend>
    <p class="text-sm text-muted-foreground">{{ texts.valuesHint }}</p>
    <TextField
      :model-value="values.title ?? ''"
      :label="itemTexts.fields.title"
      name="title"
      autocomplete="off"
      :error="valueErrors.title"
      @update:model-value="write('title', $event)"
    />
    <SelectField
      v-if="list || canReadWorkflows"
      :model-value="values.statusId ?? UNSET"
      :name="itemTexts.fields.status"
      :options="nameChoices('statusId', statuses)"
      :hint="texts.statusHint"
      :error="valueErrors.statusId"
      @update:model-value="choose('statusId', $event)"
    />
    <SelectField
      :model-value="values.typeId ?? UNSET"
      :name="itemTexts.fields.typeId"
      :options="nameChoices('typeId', types)"
      :error="valueErrors.typeId"
      @update:model-value="choose('typeId', $event)"
    />
    <SelectField
      v-if="isShown('priorityId')"
      :model-value="values.priorityId ?? UNSET"
      :name="itemTexts.fields.priorityId"
      :options="nameChoices('priorityId', priorities ?? [])"
      :error="valueErrors.priorityId"
      @update:model-value="choose('priorityId', $event)"
    />
    <SelectField
      v-if="hasEstimate && isShown('estimateId')"
      :model-value="values.estimateId ?? UNSET"
      :name="itemTexts.fields.estimateId"
      :options="nameChoices('estimateId', estimates)"
      :error="valueErrors.estimateId"
      @update:model-value="choose('estimateId', $event)"
    />
    <!-- It refers to nobody, because not everybody could view each work item that it starts. -->
    <RichTextField
      v-if="isShown('description')"
      :model-value="values.description ?? ''"
      :label="itemTexts.fields.description"
      name="description"
      surface="description"
      :most-characters="MOST_DESCRIPTION_CHARACTERS"
      :error="valueErrors.description"
      @update:model-value="write('description', $event)"
    />
    <WorkItemPeopleInput
      v-if="isShown('assignees')"
      :assignees="values.assignees ?? []"
      :primary-id="values.primaryAssigneeId ?? ''"
      :workspace-id="workspace.id"
      :list-id="list?.id"
      can-edit-assignees
      :can-edit-primary="isShown('primaryAssigneeId')"
      :errors="valueErrors"
      @update:assignees="chooseAssignees"
      @update:primary-id="choosePrimary"
    />
    <div class="grid items-start gap-5 sm:grid-cols-2">
      <TextField
        v-if="isShown('startDate')"
        :model-value="values.startDate ?? ''"
        :label="itemTexts.fields.startDate"
        name="startDate"
        type="date"
        :error="valueErrors.startDate"
        @update:model-value="write('startDate', $event)"
      />
      <TextField
        v-if="isShown('dueDate')"
        :model-value="values.dueDate ?? ''"
        :label="itemTexts.fields.dueDate"
        name="dueDate"
        type="date"
        :error="valueErrors.dueDate"
        @update:model-value="write('dueDate', $event)"
      />
    </div>
    <WorkItemLabelsInput
      v-if="labels && isShown('labelIds')"
      :model-value="values.labelIds ?? []"
      :labels="labels"
      :error="valueErrors.labelIds"
      @update:model-value="chooseLabels"
    />
    <TextField
      v-if="isShown('reviewLink')"
      :model-value="values.reviewLink ?? ''"
      :label="itemTexts.fields.reviewLink"
      name="reviewLink"
      type="url"
      autocomplete="off"
      :hint="itemTexts.reviewLinkHint"
      :error="valueErrors.reviewLink"
      @update:model-value="write('reviewLink', $event)"
    />
    <div v-for="field in customFields" :key="field.id" class="space-y-2">
      <DescribedFieldInput
        :model-value="values[toCustomFieldPath(field.key)] ?? null"
        :field="field"
        :is-required="requiredKeys.includes(field.key)"
        :list-id="list?.id"
        :error="customFieldKeys.includes(field.key) ? explainCustomField(field) : undefined"
        @update:model-value="setValues({ [toCustomFieldPath(field.key)]: $event })"
      />
      <Button
        v-if="toCustomFieldPath(field.key) in values"
        type="button"
        variant="outline"
        size="sm"
        class="touch-target"
        @click="leaveOut(toCustomFieldPath(field.key))"
      >
        {{ texts.leaveOut(field.name) }}
      </Button>
    </div>
    <SelectField
      v-if="Object.keys(addableFields).length > 1"
      model-value=""
      :name="texts.addField"
      :options="addableFields"
      :hint="texts.addFieldHint"
      @update:model-value="addField"
    />
  </fieldset>
</template>
