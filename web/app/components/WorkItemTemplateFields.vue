<script setup lang="ts">
import type { components } from "~/generated/api";
import { workItemMessages } from "~/messages/workItems";
import { workItemSettingsMessages } from "~/messages/workItemSettings";

/**
 * A template: its name, its description and the values that it fills in, with the inputs of the form for a
 * new work item. An input without a choice leaves its field out of the template. `stored` holds what the
 * API has now for each edited part that somebody else changed too, and `refusal` is why it refused the
 * form last.
 */
const props = defineProps<{
  content: WorkItemTemplateContent;
  errors: Partial<Record<string, string>>;
  refusal: unknown;
  stored?: Partial<WorkItemTemplateContent>;
  workspace: components["schemas"]["v1WorkspaceView"];
  project?: { id: string; settings: ProjectWorkItemSettings };
}>();
const emit = defineEmits<{ change: [edits: Partial<WorkItemTemplateContent>] }>();

/** The choice of a field that the template leaves alone. An empty one can mean "none". */
const UNSET = "unset";

const settingsTexts = useMessages(workItemSettingsMessages);
const messages = computed(() => settingsTexts.value.templates);
const itemTexts = useMessages(workItemMessages);
const { entries: everyType } = useWorkItemTypes(props.workspace.id);
const { entries: priorities } = useWorkItemPriorities(props.workspace.id);
const { entries: definitions } = useCustomFields(props.workspace.id);
const { canRead: canReadWorkflows } = useWorkflowReading(() => props.workspace);
const { workflows } = useWorkflowList(props.workspace.id, canReadWorkflows);

const values = computed(() => props.content.values);
const {
  fields: valueErrors,
  customFieldKeys,
  explainCustomField,
} = useWorkItemFieldErrors(
  computed(() => props.refusal),
  () => values.value,
  "values.",
);

const types = computed(() => {
  if (!props.project) return everyType.value ?? [];
  return props.project.settings.types.filter(({ isAvailable }) => isAvailable);
});
const statuses = computed(() =>
  (workflows.value ?? []).flatMap((workflow) =>
    listInitialStatuses(workflow).map(({ id, name }) => ({
      id,
      name: `${workflow.name}: ${name}`,
    })),
  ),
);
/** Not everybody who uses the template could view the same work items, so the API takes none. */
const possibleFields = computed(() =>
  (definitions.value ?? []).filter(({ type }) => type !== "work_items"),
);
const customFields = computed(() =>
  possibleFields.value.filter(({ key }) => toCustomFieldPath(key) in values.value),
);
const estimates = computed(() => listEstimates(props.project?.settings.estimationScale));
/** A template can still have an estimate from before the project stopped estimating. */
const hasEstimate = computed(
  () => estimates.value.length > 0 || values.value.estimateId !== undefined,
);
const addableFields = computed<Record<string, string>>(() => {
  const others = possibleFields.value.filter((field) => !customFields.value.includes(field));
  const names = others.map(({ key, name }) => [key, name]);
  return { "": messages.value.chooseField, ...Object.fromEntries(names) };
});

/** A field in which a template holds one choice. */
type ChoiceField = "statusId" | "typeId" | "priorityId" | "estimateId";

/** What a drop-down list offers for `field`, also a former choice that is not on offer any more. */
function nameChoices(
  field: ChoiceField,
  choices: readonly { id: string; name: string }[],
): Record<string, string> {
  const chosen = values.value[field];
  const isMissing = Boolean(chosen) && !choices.some(({ id }) => id === chosen);
  return {
    [UNSET]: messages.value.unset,
    ...(field === "priorityId" || field === "estimateId" ? { "": itemTexts.value.none } : {}),
    ...Object.fromEntries(choices.map(({ id, name }) => [id, name])),
    ...(isMissing && chosen ? { [chosen]: itemTexts.value.unnamed } : {}),
  };
}

function setValues(changes: Partial<NewWorkItem>): void {
  emit("change", { values: { ...values.value, ...changes } });
}

function leaveOut(...fields: (keyof NewWorkItem)[]): void {
  emit("change", { values: keepFields(values.value, (field) => !fields.includes(field)) });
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
  const primaryAssigneeId = keepPrimaryAssignee(assignees, values.value.primaryAssigneeId);
  const others = keepFields(
    values.value,
    (field) => field !== "assignees" && field !== "primaryAssigneeId",
  );
  if (assignees.length === 0) return emit("change", { values: others });
  emit("change", {
    values: {
      ...others,
      assignees: [...assignees],
      ...(primaryAssigneeId ? { primaryAssigneeId } : {}),
    },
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
  <div class="space-y-5">
    <CatalogFields
      :content="{ name: content.name, description: content.description }"
      :texts="messages.workspace.texts"
      :errors="errors"
      :stored="stored"
      @change="emit('change', $event)"
    />
    <fieldset class="min-w-0 space-y-5 rounded-md border p-4">
      <legend class="px-1 text-sm font-semibold">{{ messages.values }}</legend>
      <p class="text-sm text-muted-foreground">{{ messages.valuesHint }}</p>
      <TextField
        :model-value="values.title ?? ''"
        :label="itemTexts.fields.title"
        name="title"
        autocomplete="off"
        :error="valueErrors.title"
        @update:model-value="write('title', $event)"
      />
      <SelectField
        v-if="canReadWorkflows"
        :model-value="values.statusId ?? UNSET"
        :name="itemTexts.fields.status"
        :options="nameChoices('statusId', statuses)"
        :hint="messages.statusHint"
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
        :model-value="values.priorityId ?? UNSET"
        :name="itemTexts.fields.priorityId"
        :options="nameChoices('priorityId', priorities ?? [])"
        :error="valueErrors.priorityId"
        @update:model-value="choose('priorityId', $event)"
      />
      <SelectField
        v-if="hasEstimate"
        :model-value="values.estimateId ?? UNSET"
        :name="itemTexts.fields.estimateId"
        :options="nameChoices('estimateId', estimates)"
        :error="valueErrors.estimateId"
        @update:model-value="choose('estimateId', $event)"
      />
      <!-- It refers to nobody, because not everybody could view each work item that it starts. -->
      <RichTextField
        :model-value="values.description ?? ''"
        :label="itemTexts.fields.description"
        name="description"
        surface="description"
        :most-characters="MOST_DESCRIPTION_CHARACTERS"
        :error="valueErrors.description"
        @update:model-value="write('description', $event)"
      />
      <WorkItemPeopleInput
        :assignees="values.assignees ?? []"
        :primary-id="values.primaryAssigneeId ?? ''"
        :workspace-id="workspace.id"
        can-edit-assignees
        can-edit-primary
        :errors="valueErrors"
        @update:assignees="chooseAssignees"
        @update:primary-id="choosePrimary"
      />
      <div class="grid items-start gap-5 sm:grid-cols-2">
        <TextField
          :model-value="values.startDate ?? ''"
          :label="itemTexts.fields.startDate"
          name="startDate"
          type="date"
          :error="valueErrors.startDate"
          @update:model-value="write('startDate', $event)"
        />
        <TextField
          :model-value="values.dueDate ?? ''"
          :label="itemTexts.fields.dueDate"
          name="dueDate"
          type="date"
          :error="valueErrors.dueDate"
          @update:model-value="write('dueDate', $event)"
        />
      </div>
      <WorkItemLabelsInput
        v-if="project"
        :model-value="values.labelIds ?? []"
        :labels="project.settings.labels"
        :error="valueErrors.labelIds"
        @update:model-value="chooseLabels"
      />
      <TextField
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
          :is-required="false"
          :error="customFieldKeys.includes(field.key) ? explainCustomField(field) : undefined"
          @update:model-value="setValues({ [toCustomFieldPath(field.key)]: $event })"
        />
        <Button
          type="button"
          variant="outline"
          size="sm"
          class="touch-target"
          @click="leaveOut(toCustomFieldPath(field.key))"
        >
          {{ messages.leaveOut(field.name) }}
        </Button>
      </div>
      <SelectField
        v-if="Object.keys(addableFields).length > 1"
        model-value=""
        :name="messages.addField"
        :options="addableFields"
        :hint="messages.addFieldHint"
        @update:model-value="addField"
      />
    </fieldset>
  </div>
</template>
