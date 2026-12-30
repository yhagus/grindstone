<script setup lang="ts">
import { intakeMessages } from "~/messages/intake";

/**
 * What an intake form is about and what it asks. `refused` is what the API refused last, and `stored` what it
 * has now of each edited part that somebody else changed too.
 */
const props = defineProps<{
  workspaceId: string;
  projectId: string;
  refused?: RefusedForm;
  stored?: Partial<IntakeFormContent>;
  /** The stored questions that nobody is asked, because the list goes without their field. */
  unaskedIds?: readonly string[];
  /** Whether the form had a list that the user cannot open, or that is gone. */
  isListMissing?: boolean;
}>();
const content = defineModel<IntakeFormContent>({ required: true });

const messages = useMessages(intakeMessages);
const { tree } = useWorkspaceTree();
const { nameDestination } = useTreeNames();

const listNames = computed<Record<string, string>>(() => {
  const known = tree.value;
  const project = known?.find(props.projectId);
  const lists =
    known && project
      ? listBranch(known, project).filter(({ kind, isPathOnly }) => kind === "list" && !isPathOnly)
      : [];
  return Object.fromEntries([
    ["", messages.value.fields.chooseList],
    ...lists.map((list) => [list.id, known ? nameDestination(known, list) : ""]),
  ]);
});

/** Each part is marked until it is edited. */
function isRefused(part: Exclude<keyof IntakeFormContent, "questions">, path: string = part) {
  const { refused } = props;
  return refused?.paths.includes(path) && refused.content[part] === content.value[part];
}
const errors = computed(() => {
  const { invalid } = messages.value;
  return {
    name: isRefused("name") ? invalid.name : undefined,
    description: isRefused("description") ? invalid.description : undefined,
    listId: isRefused("listId") ? invalid.listId : undefined,
  };
});

function describeStored(value: string | undefined): string | undefined {
  return value === undefined ? undefined : messages.value.fields.storedNow(value);
}
const listHint = computed(() => {
  const listId = props.stored?.listId;
  if (listId) return describeStored(listNames.value[listId]);
  const { listMissing, listHint: hint } = messages.value.fields;
  return props.isListMissing && !content.value.listId ? listMissing : hint;
});

function change(edits: Partial<IntakeFormContent>): void {
  content.value = { ...content.value, ...edits };
}
</script>

<template>
  <div class="space-y-8">
    <div class="max-w-xl space-y-5">
      <TextField
        :model-value="content.name"
        :label="messages.fields.name"
        name="form-name"
        autocomplete="off"
        :hint="describeStored(stored?.name)"
        :error="errors.name"
        @update:model-value="change({ name: $event })"
      />
      <TextAreaField
        :model-value="content.description"
        :label="messages.fields.description"
        name="form-description"
        :hint="describeStored(stored?.description) ?? messages.fields.descriptionHint"
        :error="errors.description"
        @update:model-value="change({ description: $event })"
      />
      <SelectField
        :model-value="content.listId"
        :name="messages.fields.list"
        :options="listNames"
        :hint="listHint"
        :error="errors.listId"
        @update:model-value="change({ listId: $event })"
      />
    </div>
    <IntakeQuestionList
      :model-value="content.questions"
      :workspace-id="workspaceId"
      :list-id="content.listId"
      :refused="refused"
      :unasked-ids="unaskedIds ?? []"
      @update:model-value="change({ questions: $event })"
    />
    <ChoiceGroup
      :model-value="content.attachments"
      :name="messages.fields.attachments"
      :options="messages.fields.attachmentChoices"
      :hint="
        stored?.attachments && describeStored(messages.fields.attachmentChoices[stored.attachments])
      "
      @update:model-value="change({ attachments: $event })"
    />
  </div>
</template>
