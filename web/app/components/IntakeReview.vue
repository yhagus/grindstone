<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { triageMessages } from "~/messages/triage";

/**
 * Where a reviewer decides about an intake request: the possible next steps, and the form of the one that they
 * chose. When somebody else changes the request meanwhile, the input stays and a notice says what is there now.
 */
const props = defineProps<{
  workspace: { id: string; slug: string };
  project: PlanningProject;
  request: IntakeRequest;
  triage: (decision: IntakeDecision) => Promise<void>;
  accept: (values: IntakeAcceptanceValues & { updatedAt: string }) => Promise<AcceptedIntake>;
  reload: () => Promise<void>;
}>();

/** The steps in the order of their buttons. */
const STEPS: readonly TriageKind[] = [
  "accepted",
  "under_review",
  "needs_information",
  "snoozed",
  "duplicate",
  "rejected",
  "submitted",
];

const messages = useMessages(triageMessages);
const { describeApiError } = useApiErrorMessages();
const titleId = useId();
const stepTitleId = useId();
const heading = useTemplateRef("heading");
const stepHeading = useTemplateRef("stepHeading");

/** The step whose form is open, and the state of the request that its input is about. */
const open = shallowRef<{ kind: TriageKind; updatedAt: string }>();
const canReview = computed(() => props.project.permissions.includes("intake.triage"));
const steps = computed(() => {
  const next = canReview.value ? props.request.nextStatuses : [];
  return STEPS.filter((kind) => next.includes(kind)).map((kind) => ({
    kind,
    label: nameStep(kind),
    hasForm: needsForm(kind),
  }));
});

function nameStep(kind: TriageKind): string {
  const { steps: names } = messages.value.review;
  if (kind !== "under_review") return names[kind];
  switch (props.request.status.kind) {
    case "submitted":
      return names.start;
    case "snoozed":
      return names.resume;
    case "duplicate":
    case "rejected":
      return names.reopen;
    default:
      return names.continue;
  }
}

/** To go on with a review needs no words, unlike to take back what was decided. */
function needsForm(kind: TriageKind): boolean {
  if (kind === "submitted") return false;
  return kind !== "under_review" || ["duplicate", "rejected"].includes(props.request.status.kind);
}

const isStillPossible = computed(() => steps.value.some(({ kind }) => kind === open.value?.kind));
/** What somebody else did while the form was open. */
const notice = computed(() => {
  if (!open.value) return undefined;
  const { changed, over, notPermitted } = messages.value.review;
  const { status, updatedAt } = props.request;
  if (!canReview.value) return notPermitted;
  if (!isStillPossible.value) return over(status.name);
  return updatedAt === open.value.updatedAt ? undefined : changed(status.name);
});

const outcome = shallowRef<{ text: string; itemKey?: string }>();
/** Why a step without a form was refused. */
const problem = ref<string>();
const isSending = ref(false);

async function openStep(kind: TriageKind): Promise<void> {
  outcome.value = undefined;
  problem.value = undefined;
  open.value = { kind, updatedAt: props.request.updatedAt };
  await nextTick();
  stepHeading.value?.focus();
}

/** The button or the form that had the focus is gone. */
async function closeStep(): Promise<void> {
  open.value = undefined;
  await nextTick();
  heading.value?.focus();
}

/** Runs a decision about the current state of the request. A refusal shows that state, for another attempt. */
async function decide<Result>(send: (updatedAt: string) => Promise<Result>): Promise<Result> {
  try {
    return await send(props.request.updatedAt);
  } catch (refusal) {
    if (isVerdict(refusal)) await props.reload();
    await nextTick();
    throw refusal;
  }
}

async function finish(text: string, itemKey?: string): Promise<void> {
  outcome.value = { text, itemKey };
  await closeStep();
}

async function sendDecision(decision: Omit<IntakeDecision, "updatedAt">): Promise<void> {
  await decide((updatedAt) => props.triage({ ...decision, updatedAt }));
  await nextTick();
  await finish(messages.value.review.saved(props.request.status.name));
}

async function sendAcceptance(values: IntakeAcceptanceValues): Promise<void> {
  const { request, isCreated } = await decide((updatedAt) =>
    props.accept({ ...values, updatedAt }),
  );
  const { done, doneHidden, repeated, repeatedHidden } = messages.value.acceptance;
  const key = request.workItem?.key;
  if (key) await finish(isCreated ? done(key) : repeated(key), key);
  else await finish(isCreated ? doneHidden : repeatedHidden);
}

async function choose(kind: TriageKind): Promise<void> {
  if (isSending.value) return;
  if (kind === "accepted" || needsForm(kind)) return openStep(kind);
  isSending.value = true;
  outcome.value = undefined;
  problem.value = undefined;
  try {
    await sendDecision({ status: kind });
  } catch (refusal) {
    problem.value = isRefusal(refusal, "INTAKE_REQUEST_CHANGED")
      ? messages.value.refused.changed(props.request.status.name)
      : describeApiError(refusal);
  } finally {
    isSending.value = false;
  }
}
</script>

<template>
  <section
    v-if="canReview || open"
    :aria-labelledby="titleId"
    class="max-w-3xl space-y-4 rounded-lg border p-4"
  >
    <h2 :id="titleId" ref="heading" tabindex="-1" class="text-xl font-semibold outline-none">
      {{ messages.review.title }}
    </h2>
    <p role="status" :class="outcome ? 'text-sm wrap-anywhere' : 'sr-only'">
      <template v-if="outcome">
        {{ outcome.text }}
        <NuxtLink
          v-if="outcome.itemKey"
          :to="toWorkItemPath(workspace.slug, outcome.itemKey)"
          class="inline-flex touch-target items-center rounded-sm font-medium underline underline-offset-4"
        >
          {{ messages.acceptance.open(outcome.itemKey) }}
        </NuxtLink>
      </template>
    </p>

    <section v-if="open" :aria-labelledby="stepTitleId" class="space-y-4">
      <h3
        :id="stepTitleId"
        ref="stepHeading"
        tabindex="-1"
        class="text-sm font-semibold outline-none"
      >
        {{ nameStep(open.kind) }}
      </h3>
      <Alert v-if="notice" variant="destructive">
        <CircleAlert aria-hidden="true" />
        <AlertDescription>{{ notice }}</AlertDescription>
      </Alert>
      <IntakeAcceptance
        v-if="open.kind === 'accepted'"
        :workspace-id="workspace.id"
        :project-id="project.id"
        :request="request"
        :send="sendAcceptance"
        :is-locked="!isStillPossible"
        @cancelled="closeStep"
      />
      <IntakeDecisionForm
        v-else
        :key="open.kind"
        :workspace-id="workspace.id"
        :request="request"
        :kind="open.kind"
        :send="sendDecision"
        :is-locked="!isStillPossible"
        @cancelled="closeStep"
      />
    </section>
    <template v-else-if="steps.length > 0">
      <p v-if="!outcome" class="text-sm text-muted-foreground">{{ messages.review.detail }}</p>
      <p v-if="problem" role="alert" class="text-sm text-destructive">{{ problem }}</p>
      <div role="group" :aria-labelledby="titleId" class="flex flex-wrap gap-2">
        <Button
          v-for="{ kind, label, hasForm } in steps"
          :key="kind"
          type="button"
          :variant="kind === 'accepted' ? 'default' : 'outline'"
          class="touch-target aria-disabled:opacity-50"
          :aria-disabled="isSending"
          :aria-expanded="hasForm ? false : undefined"
          @click="choose(kind)"
        >
          <component :is="TRIAGE_ICONS[kind]" aria-hidden="true" />{{ label }}
        </Button>
      </div>
    </template>
    <p v-else-if="request.status.kind === 'accepted'" class="text-sm text-muted-foreground">
      {{ messages.review.accepted }}
    </p>
    <p v-else class="text-sm text-muted-foreground">{{ messages.review.projectArchived }}</p>
  </section>
</template>
