<script setup lang="ts">
import { Plus } from "@lucide/vue";

import { approvalMessages } from "~/messages/approvals";
import type { ApprovalMessages } from "~/messages/approvals";

/**
 * Edits the steps of an approval: who reviews in each, how many of them have to approve, and in which order the
 * steps open. It knows nothing about a work item, so that whoever holds it says with `offer` whom to choose from.
 * `refused` are the steps that `problems` are about, by their places there. Each is marked until it is edited.
 */
const props = defineProps<{
  offer: ApprovalOffer;
  /** Names of those who were chosen before and may not be on offer any more. */
  known?: KnownReviewers;
  refused: readonly ApprovalStepDraft[];
  problems: readonly ApprovalStepProblem[];
  /** Replaces what a refusal means about a work item, where the steps are not about a certain one. */
  explanations?: Pick<
    ApprovalMessages["edit"],
    "personUnavailable" | "roleUnavailable" | "thresholdOutOfReach"
  >;
}>();
const steps = defineModel<readonly ApprovalStepDraft[]>({ required: true });

const messages = useMessages(approvalMessages);
const frame = useTemplateRef("frame");
const isFull = computed(() => steps.value.length >= MOST_APPROVAL_STEPS);

const items = computed(() =>
  steps.value.map((step, index) => {
    const people = listPeople(step);
    return {
      id: step.id,
      label: messages.value.step.title(index + 1),
      step,
      people,
      roles: listRoles(step),
      problems: explain(step, Object.keys(people).length > 0),
    };
  }),
);

/** Everybody on offer, and first those who are chosen but not on offer, so that the user can take them out. */
function listPeople({ userIds }: ApprovalStepDraft): Record<string, string> {
  const { people } = props.offer;
  const lost = userIds.filter((id) => !people.some((person) => person.id === id));
  return Object.fromEntries([
    ...lost.map((id) => [id, nameLostPerson(id)]),
    ...people.map(({ id, name, email }) => [id, `${name} (${email})`]),
  ]);
}

function listRoles({ roleIds }: ApprovalStepDraft): Record<string, string> {
  const { roles } = props.offer;
  const { roleWithPeople } = messages.value.edit;
  const lost = roleIds.filter((id) => !roles.some((role) => role.id === id));
  return Object.fromEntries([
    ...lost.map((id) => [id, nameLostRole(id)]),
    ...roles.map(({ id, name, peopleCount }) => [
      id,
      peopleCount === undefined ? name : roleWithPeople(name, peopleCount),
    ]),
  ]);
}

function nameLostPerson(id: string): string {
  const { unknownPerson, deletedPerson, noLongerOffered } = messages.value.edit;
  const person = props.known?.people.find((each) => each.id === id);
  if (!person) return unknownPerson;
  return person.name === undefined ? deletedPerson : noLongerOffered(person.name);
}

function nameLostRole(id: string): string {
  const name = props.known?.roles.find((each) => each.id === id)?.name;
  return name === undefined
    ? messages.value.step.deletedRole
    : messages.value.edit.noLongerOffered(name);
}

function explain(
  step: ApprovalStepDraft,
  hasPeople: boolean,
): Partial<Record<"people" | "roles" | "threshold", string>> {
  // An edit makes a new object, so the refusal is no longer about it.
  const index = props.refused.indexOf(step);
  const parts = props.problems
    .filter((problem) => index >= 0 && problem.index === index)
    .map(({ part }) => part);
  const { noReviewers, personUnavailable, roleUnavailable, thresholdInvalid, thresholdOutOfReach } =
    {
      ...messages.value.edit,
      ...props.explanations,
    };
  const thresholdProblem = isApprovalThreshold(step.threshold)
    ? thresholdOutOfReach
    : thresholdInvalid;
  const missing = parts.includes("reviewers") ? noReviewers : undefined;
  // Without anybody to choose, the group of the people is not there to say it.
  const missingBesideRoles = hasPeople ? undefined : missing;
  return {
    people: parts.includes("userIds") ? personUnavailable : missing,
    roles: parts.includes("roleIds") ? roleUnavailable : missingBesideRoles,
    threshold: parts.includes("threshold") ? thresholdProblem : undefined,
  };
}

function change(id: string, edits: Partial<ApprovalStepDraft>): void {
  steps.value = steps.value.map((step) => (step.id === id ? { ...step, ...edits } : step));
}

function remove(id: string): void {
  steps.value = steps.value.filter((step) => step.id !== id);
}

function move(id: string, direction: -1 | 1): void {
  const from = steps.value.findIndex((step) => step.id === id);
  const arranged = [...steps.value];
  arranged.splice(from + direction, 0, ...arranged.splice(from, 1));
  steps.value = arranged;
}

async function add(): Promise<void> {
  if (isFull.value) return;
  const step = startApprovalStep();
  steps.value = [...steps.value, step];
  await nextTick();
  const fields = frame.value?.querySelector(`[data-step-id="${step.id}"]`);
  fields?.querySelector<HTMLElement>("[role='checkbox'], input")?.focus();
}
</script>

<template>
  <div ref="frame" class="space-y-4">
    <p v-if="offer.people.length + offer.roles.length === 0" class="text-sm">
      {{ messages.edit.nobodyOffered }}
    </p>
    <p class="text-sm text-muted-foreground">{{ messages.edit.order }}</p>
    <ArrangeableList
      :title="messages.edit.title"
      :items="items"
      :is-fixed="items.length < 2"
      @move="move"
    >
      <template #default="{ item }">
        <Button
          v-if="items.length > 1"
          type="button"
          variant="outline"
          size="sm"
          class="touch-target"
          :aria-label="messages.edit.removeNamed(item.label)"
          @click="remove(item.id)"
        >
          {{ messages.edit.remove }}
        </Button>
      </template>
      <template #below="{ item: { id, label, step, people, roles, problems: wrong } }">
        <div role="group" :aria-label="label" :data-step-id="id" class="max-w-xl space-y-4 py-2">
          <CheckboxGroup
            v-if="Object.keys(people).length > 0"
            :model-value="step.userIds"
            :name="messages.edit.people"
            :options="people"
            :error="wrong.people"
            @update:model-value="change(id, { userIds: $event })"
          />
          <CheckboxGroup
            v-if="Object.keys(roles).length > 0"
            :model-value="step.roleIds"
            :name="messages.edit.roles"
            :options="roles"
            :error="wrong.roles"
            @update:model-value="change(id, { roleIds: $event })"
          />
          <TextField
            :model-value="step.threshold"
            :label="messages.edit.threshold"
            :hint="messages.edit.thresholdHint"
            :error="wrong.threshold"
            inputmode="numeric"
            autocomplete="off"
            class="max-w-24"
            @update:model-value="change(id, { threshold: $event })"
          />
        </div>
      </template>
    </ArrangeableList>
    <p v-if="isFull" class="text-sm">{{ messages.edit.full(MOST_APPROVAL_STEPS) }}</p>
    <Button v-else type="button" variant="outline" class="touch-target" @click="add">
      <Plus aria-hidden="true" />{{ messages.edit.add }}
    </Button>
  </div>
</template>
