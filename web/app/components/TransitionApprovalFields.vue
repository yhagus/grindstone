<script setup lang="ts">
import { TriangleAlert } from "@lucide/vue";

import { approvalMessages } from "~/messages/approvals";

/**
 * Edits the approval that a transition requires: its steps, and the fields whose change needs another review.
 * `refused` and `problems` are those of `<ApprovalStepFields>`.
 */
const props = defineProps<{
  workspaceId: string;
  /** What is stored, with the names of everybody in it. */
  stored?: ApprovalPolicy;
  /** Every role of the workspace. `undefined` until they are loaded. */
  roles: ApprovalOffer["roles"] | undefined;
  refused: readonly ApprovalStepDraft[];
  problems: readonly ApprovalStepProblem[];
}>();
const policy = defineModel<ApprovalPolicyDraft>({ required: true });

const messages = useMessages(approvalMessages);
const { nameFields } = useApprovalTexts();
const {
  people,
  failure: peopleFailure,
  reload: reloadPeople,
} = useAssignablePeople(props.workspaceId, () => undefined);
const {
  entries: customFields,
  failure: customFieldsFailure,
  reload: reloadCustomFields,
} = useCustomFields(props.workspaceId);
const titleId = useId();
const fieldsTitleId = useId();
const fieldsDetailId = useId();

const offer = computed(
  () => people.value && props.roles && { people: people.value, roles: props.roles },
);
const known = computed(() => props.stored && listKnownReviewers(props.stored.steps));
/** Whether a step names somebody who is gone. The API then refuses every change of the requirements. */
const hasLostReviewer = computed(() => {
  if (!offer.value) return false;
  const offeredIds = new Set([...offer.value.people, ...offer.value.roles].map(({ id }) => id));
  return policy.value.steps.some(({ userIds, roleIds }) =>
    [...userIds, ...roleIds].some((id) => !offeredIds.has(id)),
  );
});

const standardOptions = computed(() =>
  Object.fromEntries(MATERIAL_FIELDS.map((key) => [key, nameFields([{ key }])])),
);
const customOptions = computed(() => {
  const fields = customFields.value ?? [];
  const lost = policy.value.customFields.filter(
    (key) => !fields.some((field) => field.key === key),
  );
  return Object.fromEntries([
    ...lost.map((key) => [key, messages.value.policy.deletedField(key)]),
    ...fields.map(({ key, name }) => [key, `${name} (${key})`]),
  ]);
});

function change(edits: Partial<ApprovalPolicyDraft>): void {
  policy.value = { ...policy.value, ...edits };
}

defineExpose({ reload: () => Promise.all([reloadPeople(), reloadCustomFields()]) });
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-4">
    <h5 :id="titleId" class="font-medium">{{ messages.policy.title }}</h5>
    <Alert v-if="hasLostReviewer" variant="warning">
      <TriangleAlert aria-hidden="true" />
      <AlertDescription>{{ messages.policy.lost }}</AlertDescription>
    </Alert>
    <LoadFailure v-if="peopleFailure && !people" :error="peopleFailure" @retry="reloadPeople" />
    <p v-else-if="!offer" role="status" class="text-muted-foreground">
      {{ messages.edit.loading }}
    </p>
    <ApprovalStepFields
      v-else
      :model-value="policy.steps"
      :offer="offer"
      :known="known"
      :refused="refused"
      :problems="problems"
      :explanations="messages.policy"
      @update:model-value="change({ steps: $event })"
    />
    <div
      role="group"
      :aria-labelledby="fieldsTitleId"
      :aria-describedby="fieldsDetailId"
      class="max-w-xl space-y-4"
    >
      <div class="space-y-1">
        <h6 :id="fieldsTitleId" class="font-medium">{{ messages.policy.fields }}</h6>
        <p :id="fieldsDetailId" class="text-muted-foreground">{{ messages.policy.fieldsDetail }}</p>
        <p v-if="policy.fields.length + policy.customFields.length === 0" class="text-warning">
          {{ messages.policy.noFields }}
        </p>
      </div>
      <CheckboxGroup
        :model-value="policy.fields"
        :name="messages.policy.standardFields"
        :options="standardOptions"
        @update:model-value="change({ fields: $event })"
      />
      <LoadFailure
        v-if="customFieldsFailure && !customFields"
        :error="customFieldsFailure"
        @retry="reloadCustomFields"
      />
      <p v-else-if="!customFields" role="status" class="text-muted-foreground">
        {{ messages.policy.loadingCustomFields }}
      </p>
      <CheckboxGroup
        v-else-if="Object.keys(customOptions).length > 0"
        :model-value="policy.customFields"
        :name="messages.policy.customFields"
        :options="customOptions"
        @update:model-value="change({ customFields: $event })"
      />
    </div>
  </section>
</template>
