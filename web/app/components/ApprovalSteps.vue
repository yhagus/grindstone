<script setup lang="ts">
import { approvalMessages } from "~/messages/approvals";

/** The steps of a submission in their order, each with its state, its reviewers and every decision. */
defineProps<{ steps: readonly ApprovalStep[] }>();

const messages = useMessages(approvalMessages);
const { describeStep, namePerson } = useApprovalTexts();
const { formatDateTime } = useDates();

function countGiven(step: ApprovalStep): number {
  return step.decisions.filter(({ decision }) => decision === "approved").length;
}

function describeDecision({ decision, reviewer }: ApprovalDecision): string {
  const { decided, decidedOtherwise } = messages.value.step;
  return (decided[decision] ?? decidedOtherwise)(namePerson(reviewer));
}

function isUndecided({ state }: ApprovalStep): boolean {
  return state === "open" || state === "waiting";
}
</script>

<template>
  <ol class="space-y-3">
    <li v-for="(step, index) in steps" :key="index" class="space-y-1 border-l pl-3">
      <div class="flex flex-wrap items-center gap-x-3 gap-y-1">
        <p class="font-medium">{{ messages.step.title(index + 1) }}</p>
        <AutomationMark v-bind="describeStep(step.state)" />
        <p class="text-muted-foreground">
          {{ messages.step.approvals(countGiven(step), step.threshold) }}
        </p>
      </div>
      <ApprovalStepReviewers
        :reviewers="step.reviewers"
        :roles="step.roles"
        :shows-eligibility="isUndecided(step)"
      />
      <p v-if="step.decisions.length === 0" class="text-muted-foreground">
        {{ messages.step.noDecisions }}
      </p>
      <ul v-else :aria-label="messages.step.decisions" class="space-y-1">
        <li v-for="decision in step.decisions" :key="decision.decidedAt" class="wrap-anywhere">
          {{ describeDecision(decision) }}
          <time :datetime="decision.decidedAt" class="text-muted-foreground">
            {{ formatDateTime(decision.decidedAt) }}
          </time>
          <p v-if="decision.reason" class="whitespace-pre-line">
            <span class="text-muted-foreground">{{ messages.step.reason }}:</span>
            {{ decision.reason }}
          </p>
        </li>
      </ul>
    </li>
  </ol>
</template>
