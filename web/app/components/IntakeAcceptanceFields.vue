<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { triageMessages } from "~/messages/triage";
import { workItemMessages } from "~/messages/workItems";

/**
 * The fields of `<IntakeAcceptanceForm>`. They start with the title and the answers of the request, and the
 * description with the answers that have no field in the list. What can go nowhere is named below them.
 */
const props = defineProps<{
  workspaceId: string;
  listId: string;
  request: IntakeRequest;
  form: WorkItemForm;
  definedFields: readonly CustomField[];
  reloadForm: () => Promise<void>;
  send: (values: IntakeAcceptanceValues) => Promise<void>;
  isLocked: boolean;
}>();
const entered = defineModel<Partial<NewWorkItem>>("entered", { required: true });

const messages = useMessages(triageMessages);
const itemTexts = useMessages(workItemMessages);
const { describeApiError } = useApiErrorMessages();
const describeMissingFields = useMissingFieldTexts();
const describeValue = useFieldValueTexts(props.workspaceId);
const { dropStaleReferences } = useNewDescription(props.workspaceId, () => props.listId);

const unplaced = computed(() =>
  listUnplacedAnswers(props.form, props.request, props.definedFields),
);
const described = computed(() => unplaced.value.filter(({ keptReason }) => !keptReason));
const kept = computed(() => unplaced.value.filter(({ keptReason }) => keptReason));
/** The fields whose answers the user chose to leave out. Another list asks again, because it has other fields. */
const chosenKeys = ref<readonly string[]>([]);

const startingDescription = computed(() =>
  describeAnswers(
    described.value.map(({ answer }) => {
      const field = toQuestionField(answer, answer.questionId);
      return {
        label: answer.label,
        text: describeValue(field, readFieldValue(answer.value)) ?? "",
      };
    }),
  ),
);
const { content, edits } = useRebasedEdit(() =>
  startWorkItem(props.form, readAcceptance(props.form, props.request, startingDescription.value)),
);
/** `unfitting` is what the user entered for another list. It stays for when they go back. */
const { fitting, unfitting } = fitToList(props.form, entered.value);
content.value = applyEdits<NewWorkItem>(content.value, fitting);
watch(
  edits,
  (current) => {
    entered.value = { ...unfitting, ...current };
  },
  { flush: "sync" },
);

/** Whether the acceptance is on its way. The fields are free again before the first refused one gets the focus. */
const isSending = ref(false);

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  if (props.isLocked) return;
  const description = dropStaleReferences(content.value.description);
  const describedKeys = described.value.flatMap(({ fieldKey }) => fieldKey ?? []);
  isSending.value = true;
  try {
    await props.send(
      toAcceptanceValues(
        props.listId,
        props.form,
        props.request,
        [...describedKeys, ...chosenKeys.value],
        { ...content.value, description },
      ),
    );
  } catch (refusal) {
    // What the list takes, or what the user may set, can have changed.
    if (isVerdict(refusal)) await props.reloadForm();
    throw refusal;
  } finally {
    isSending.value = false;
  }
});
const {
  fields: errors,
  isExplained,
  customFieldKeys,
  explainCustomField,
} = useWorkItemFieldErrors(error, () => content.value);

/** The fields that the API refused because the user has not left their answers out yet. */
const undecidedKeys = computed(() =>
  kept.value
    .flatMap(({ fieldKey }) => fieldKey ?? [])
    .filter((key) => customFieldKeys.value.includes(key) && !chosenKeys.value.includes(key)),
);

const customFields = computed(() =>
  props.form.fields.map(toFormField).filter(({ field }) => canSet(toCustomFieldPath(field.key))),
);
const problem = computed(() => {
  const { value: refusal } = error;
  if (!refusal) return undefined;
  // The notice above the form and the list say these themselves.
  const isSaidElsewhere =
    isRefusal(refusal, "INTAKE_REQUEST_CHANGED") ||
    isRefusal(refusal, "INTAKE_TRANSITION_NOT_ALLOWED") ||
    isRefusal(refusal, "INTAKE_DESTINATION_UNAVAILABLE") ||
    rejectedFields(refusal).includes("listId");
  if (isSaidElsewhere) return undefined;
  const otherKeys = customFieldKeys.value.filter((key) => !undecidedKeys.value.includes(key));
  const missing = describeMissingFields(refusal, props.form, otherKeys);
  if (missing) return missing;
  const isBeside = isExplained.value || customFieldKeys.value.length > 0;
  return isBeside ? messages.value.acceptance.refused : describeApiError(refusal);
});

const statuses = computed(() =>
  Object.fromEntries(props.form.statuses.map(({ id, name }) => [id, name])),
);

function canSet(field: keyof WorkItemValues): boolean {
  return canSetInForm(props.form, field);
}

function change(changes: Partial<Pick<NewWorkItem, "title" | "statusId" | "description">>): void {
  content.value = { ...content.value, ...changes };
}

function changeCustomField({ key }: CustomField, value: CustomFieldValue): void {
  content.value = { ...content.value, [toCustomFieldPath(key)]: value };
}

function readCustomValue({ key }: CustomField): CustomFieldValue {
  return content.value[toCustomFieldPath(key)] ?? null;
}
</script>

<template>
  <!-- The API validates the fields, so the browser's own messages are turned off. -->
  <form class="space-y-5" novalidate @submit.prevent="submit">
    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>
    <fieldset :disabled="isSending" class="min-w-0 space-y-5">
      <TextField
        :model-value="content.title"
        :label="itemTexts.fields.title"
        name="title"
        autocomplete="off"
        :hint="messages.acceptance.titleHint"
        :error="errors.title"
        @update:model-value="change({ title: $event })"
      />
      <SelectField
        :model-value="content.statusId"
        :name="itemTexts.fields.status"
        :options="statuses"
        :hint="itemTexts.create.statusHint"
        :error="errors.statusId"
        @update:model-value="change({ statusId: $event })"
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
      <div v-if="canSet('description')" class="space-y-2">
        <NewWorkItemDescription
          :model-value="content.description"
          :workspace-id="workspaceId"
          :list-id="listId"
          :error="errors.description"
          :is-disabled="isSending"
          @update:model-value="change({ description: $event })"
        />
        <p v-if="described.length > 0" class="text-sm text-muted-foreground">
          {{ messages.acceptance.descriptionHint }}
        </p>
      </div>
      <IntakeKeptAnswers
        v-if="kept.length > 0"
        v-model="chosenKeys"
        :answers="kept"
        :undecided-keys="undecidedKeys"
      />
    </fieldset>
    <Button
      type="submit"
      class="touch-target aria-disabled:opacity-50"
      :aria-disabled="isSubmitting || isLocked"
    >
      {{ isSubmitting ? messages.acceptance.submitting : messages.acceptance.submit }}
    </Button>
  </form>
</template>
