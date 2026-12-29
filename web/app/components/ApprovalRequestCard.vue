<script setup lang="ts">
import { ChevronDown } from "@lucide/vue";

import { approvalMessages } from "~/messages/approvals";

/**
 * One approval request: what it is about, how far it got and whose turn it is, with everything that the user can do
 * about it now. The former submissions stand below the latest one.
 */
const props = defineProps<{
  workspaceId: string;
  itemId: string;
  request: ApprovalRequest;
  /** Whether the user was led to it. */
  isLinked: boolean;
  /** The approval that the transition requires now, if it requires one. */
  policy?: ApprovalPolicy;
  /** Whether the user may make the transition now, as far as the interface knows. */
  canMove: boolean;
  /** Sends a change and ends once `request` is the state after it, also after a refusal. */
  change: (send: (calls: ApprovalCalls) => Promise<ApprovalRequest>) => Promise<void>;
  /** Runs what takes its own button away. */
  runForButton: (
    change: () => Promise<ApprovalOutcome>,
    isButtonThere: () => boolean,
  ) => Promise<void>;
}>();
const emit = defineEmits<{ done: [outcome: ApprovalOutcome] }>();

const messages = useMessages(approvalMessages);
const {
  nameTransition,
  namePerson,
  nameFields,
  describeSubmission,
  yourTurn,
  listAwaited,
  explainRefusal,
} = useApprovalTexts();
const { formatDateTime } = useDates();
const titleId = useId();
const stepsId = useId();
const earlierId = useId();

const submission = computed(() => props.request.submission);
const title = computed(() => nameTransition(props.request));
const turn = computed(() => findApprovalTurn(props.request));
const rejection = computed(() => findRejection(submission.value));
/** What the review waits for, unless nobody can decide about it at all. */
const progress = computed(() => {
  const { steps } = submission.value;
  const index = findOpenStep(submission.value);
  const step = steps[index];
  if (!step || !props.request.isCurrent) return undefined;
  const { needs, awaited, nobodyAwaited } = messages.value.request;
  const reviewers = listAwaited(step);
  return {
    needs: needs(index + 1, steps.length, countMissingApprovals(step)),
    awaited: reviewers ? awaited(reviewers) : nobodyAwaited,
  };
});
const isStuck = computed(() => submission.value.state === "pending" && !props.request.isCurrent);

/** What the approval means for the transition, as long as it can still count. */
const effects = computed((): string[] => {
  const { state, isRequired, usedAt } = submission.value;
  if (!props.policy || !["pending", "approved"].includes(state) || usedAt) return [];
  const { required, notCounting, endsWith, ready, notGranted } = messages.value.request;
  if (!isRequired) return [notCounting];
  const lines: string[] = [];
  if (state === "pending") lines.push(required);
  // Elsewhere, the approval waits for the work item to return.
  else if (props.request.isCurrent) lines.push(props.canMove ? ready : notGranted);
  const material = nameFields(props.policy.materialFields);
  if (material) lines.push(endsWith(material));
  return lines;
});

const areStepsShown = ref(submission.value.state === "pending" || props.isLinked);
watch(
  () => props.isLinked,
  (isLinked) => {
    if (isLinked) areStepsShown.value = true;
  },
);
const stepsLabel = computed(() =>
  areStepsShown.value ? messages.value.request.hideSteps : messages.value.request.showSteps,
);
const areEarlierShown = ref(false);
const earlierLabel = computed(() => messages.value.submissions.show(submission.value.number - 1));

function decide(seen: ApprovalTurn, verdict: ApprovalVerdict): Promise<void> {
  return props.change((calls) => calls.decide(props.request.id, seen, verdict));
}

function withdraw(): Promise<void> {
  return props.runForButton(
    async () => {
      await props.change(({ withdraw: send }) => send(props.request.id, submission.value.number));
      return "withdrawn";
    },
    () => props.request.canWithdraw,
  );
}

/** What the open form for another submission begins with, and which one that follows. */
const resubmission = shallowRef<{
  number: number;
  start: ApprovalStepDraft[];
  known: KnownReviewers;
}>();
const resubmitButton = useTemplateRef("resubmitButton");
const isResubmitBlocked = computed(
  () => !props.request.canResubmit || resubmission.value?.number !== submission.value.number,
);

function startResubmission(): void {
  const { number, steps } = submission.value;
  resubmission.value = {
    number,
    start: toApprovalStepDrafts(steps),
    known: listKnownReviewers(steps),
  };
}

async function resubmit(steps?: ApprovalStepDefinition[]): Promise<void> {
  const { value: former } = resubmission;
  if (!former) return;
  await props.change((calls) => calls.resubmit(props.request.id, former.number, steps));
  resubmission.value = undefined;
  areStepsShown.value = true;
  emit("done", "resubmitted");
}

async function closeResubmission(): Promise<void> {
  resubmission.value = undefined;
  await nextTick();
  resubmitButton.value?.querySelector("button")?.focus();
}
</script>

<template>
  <article
    :aria-labelledby="titleId"
    :data-approval-id="request.id"
    tabindex="-1"
    class="scroll-mt-28 space-y-3 rounded-lg border p-3 outline-none focus-visible:ring-2"
    :class="{ 'border-theme': isLinked }"
  >
    <header class="space-y-1">
      <div class="flex flex-wrap items-center gap-x-3 gap-y-1">
        <h3 :id="titleId" class="font-semibold wrap-anywhere">{{ title }}</h3>
        <AutomationMark v-bind="describeSubmission(submission.state)" />
        <AutomationMark v-if="turn" v-bind="yourTurn" />
      </div>
      <p class="wrap-anywhere text-muted-foreground">
        {{ messages.request.requestedBy(namePerson(request.requester)) }} ·
        <time :datetime="request.createdAt">{{ formatDateTime(request.createdAt) }}</time>
      </p>
      <p v-if="submission.number > 1" class="wrap-anywhere text-muted-foreground">
        {{ messages.request.submission(submission.number, namePerson(submission.submittedBy)) }} ·
        <time :datetime="submission.submittedAt">{{ formatDateTime(submission.submittedAt) }}</time>
      </p>
    </header>

    <p v-if="isStuck" class="text-warning">
      {{ messages.request.notCurrent(request.fromStatus.name, request.toStatus.name) }}
    </p>
    <div v-else-if="progress" class="space-y-1 wrap-anywhere">
      <p>{{ progress.needs }}</p>
      <p>{{ progress.awaited }}</p>
    </div>
    <div v-if="rejection" class="border-l-2 border-destructive pl-3 wrap-anywhere">
      <p class="font-medium">{{ messages.request.rejection(namePerson(rejection.reviewer)) }}</p>
      <p class="whitespace-pre-line">{{ rejection.reason }}</p>
    </div>

    <ApprovalEnding :submission="submission" />
    <div v-if="effects.length > 0" class="space-y-1 wrap-anywhere text-muted-foreground">
      <p v-for="effect in effects" :key="effect">{{ effect }}</p>
    </div>

    <ApprovalDecisionForm
      :subject="title"
      :turn="turn"
      :decide="decide"
      @decided="emit('done', $event)"
    />

    <div class="flex flex-wrap items-start gap-2">
      <Button
        type="button"
        variant="ghost"
        size="sm"
        class="touch-target"
        :aria-expanded="areStepsShown"
        :aria-controls="stepsId"
        :aria-label="messages.decide.actionFor(stepsLabel, title)"
        @click="areStepsShown = !areStepsShown"
      >
        <ChevronDown aria-hidden="true" :class="{ '-rotate-90': !areStepsShown }" />
        {{ stepsLabel }}
      </Button>
      <span v-if="request.canResubmit && !resubmission" ref="resubmitButton" class="inline-flex">
        <Button
          type="button"
          variant="outline"
          size="sm"
          class="touch-target"
          :aria-label="messages.decide.actionFor(messages.resubmit.open, title)"
          @click="startResubmission"
        >
          {{ messages.resubmit.open }}
        </Button>
      </span>
      <RowAction
        v-if="request.canWithdraw"
        :label="messages.withdraw.submit"
        :subject="title"
        :question="messages.withdraw.question"
        :run="withdraw"
        :explain="explainRefusal"
      />
    </div>

    <div v-show="areStepsShown" :id="stepsId"><ApprovalSteps :steps="submission.steps" /></div>

    <ApprovalStepsForm
      v-if="resubmission"
      :workspace-id="workspaceId"
      :item-id="itemId"
      :start="resubmission.start"
      :known="resubmission.known"
      :policy="policy"
      :requester-id="request.requester?.id"
      :submit-label="messages.resubmit.submit"
      :blocked="isResubmitBlocked ? messages.resubmit.impossible : undefined"
      :send="resubmit"
      :explain="explainRefusal"
      @closed="closeResubmission"
    >
      <p>{{ policy ? messages.resubmit.detailDictated : messages.resubmit.detail }}</p>
    </ApprovalStepsForm>

    <template v-if="submission.number > 1">
      <Button
        type="button"
        variant="ghost"
        size="sm"
        class="touch-target"
        :aria-expanded="areEarlierShown"
        :aria-controls="earlierId"
        :aria-label="messages.decide.actionFor(earlierLabel, title)"
        @click="areEarlierShown = !areEarlierShown"
      >
        <ChevronDown aria-hidden="true" :class="{ '-rotate-90': !areEarlierShown }" />
        {{ earlierLabel }}
      </Button>
      <div v-show="areEarlierShown" :id="earlierId">
        <ApprovalEarlierSubmissions
          v-if="areEarlierShown"
          :workspace-id="workspaceId"
          :item-id="itemId"
          :request="request"
        />
      </div>
    </template>
  </article>
</template>
