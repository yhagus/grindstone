<script setup lang="ts">
import { approvalMessages } from "~/messages/approvals";

/** The form for another submission of a request. It begins with the steps of the one that is there when it opens. */
const props = defineProps<{
  workspaceId: string;
  itemId: string;
  request: ApprovalRequest;
  /** The approval that the transition requires now, if it requires one. */
  policy?: ApprovalPolicy;
  /** Sends a change and ends once `request` is the state after it, also after a refusal. */
  change: (send: (calls: ApprovalCalls) => Promise<ApprovalRequest>) => Promise<void>;
}>();
const emit = defineEmits<{ closed: []; resubmitted: [] }>();

const messages = useMessages(approvalMessages);
const { explainRefusal } = useApprovalTexts();

/** The submission that this one follows. */
const former = props.request.submission;
const start = toApprovalStepDrafts(former.steps);
const known = listKnownReviewers(former.steps);
const isBlocked = computed(
  () => !props.request.canResubmit || props.request.submission.number !== former.number,
);

async function resubmit(steps?: ApprovalStepDefinition[]): Promise<void> {
  await props.change((calls) => calls.resubmit(props.request.id, former.number, steps));
  emit("resubmitted");
}
</script>

<template>
  <ApprovalStepsForm
    :workspace-id="workspaceId"
    :item-id="itemId"
    :start="start"
    :known="known"
    :policy="policy"
    :requester-id="request.requester?.id"
    :submit-label="messages.resubmit.submit"
    :blocked="isBlocked ? messages.resubmit.impossible : undefined"
    :send="resubmit"
    :explain="explainRefusal"
    @closed="emit('closed')"
  >
    <p>{{ policy ? messages.resubmit.detailDictated : messages.resubmit.detail }}</p>
  </ApprovalStepsForm>
</template>
