<script setup lang="ts">
import { approvalMessages } from "~/messages/approvals";

/**
 * The approval request that a notification is about, in the state that it has now, with the decision when it is the
 * turn of the user.
 */
const props = defineProps<{
  workspaceId: string;
  notification: InboxNotification;
  /** Reads the inbox again. */
  reload: () => Promise<unknown>;
}>();

const messages = useMessages(approvalMessages);
const { describeSubmission, yourTurn } = useApprovalTexts();
const frame = useTemplateRef("frame");

const approval = computed(() => props.notification.approval);
const outcome = ref<ApprovalVerdict["decision"]>();
const subject = computed(() => {
  if (!approval.value) return "";
  const { fromStatus, toStatus } = approval.value;
  return messages.value.transition(fromStatus, toStatus);
});
const turn = computed((): ApprovalTurn | undefined => {
  const { canDecide, submission, step } = approval.value ?? {};
  if (!canDecide || submission === undefined || step === undefined) return undefined;
  return { submission, step };
});
/** Until the inbox is read again, it still offers what the user just decided. */
const decidedTurn = shallowRef<ApprovalTurn>();
const openTurn = computed(() => (isSame(turn.value, decidedTurn.value) ? undefined : turn.value));
const isNothingToDecide = computed(
  () =>
    props.notification.kind === "approval_requested" &&
    approval.value?.state === "pending" &&
    !openTurn.value,
);
// The next step can be the turn of the user again.
watch(openTurn, (current) => {
  if (current) outcome.value = undefined;
});

/** The request and its work item stay the same as long as the entry does. */
const { item } = props.notification;
const calls = item && useApprovalCalls(props.workspaceId, item.id);

async function decide(seen: ApprovalTurn, verdict: ApprovalVerdict): Promise<void> {
  if (!calls || !approval.value) return;
  try {
    await calls.decide(approval.value.requestId, seen, verdict);
  } catch (refusal) {
    if (isVerdict(refusal) && !isRefusal(refusal, "VALIDATION_FAILED")) await props.reload();
    throw refusal;
  }
  decidedTurn.value = seen;
  void props.reload();
}

async function handleDecided(decision: ApprovalVerdict["decision"]): Promise<void> {
  outcome.value = decision;
  await nextTick();
  if (document.activeElement === document.body) frame.value?.focus({ preventScroll: true });
}
</script>

<template>
  <div v-if="approval" ref="frame" tabindex="-1" class="space-y-2 outline-none">
    <p class="flex flex-wrap items-center gap-2">
      <AutomationMark v-bind="describeSubmission(approval.state)" />
      <AutomationMark v-if="openTurn" v-bind="yourTurn" />
      <span v-else-if="isNothingToDecide && !outcome" class="text-muted-foreground">
        {{ messages.inbox.nothingToDecide }}
      </span>
    </p>
    <p role="status" class="empty:hidden">{{ outcome && messages.outcome[outcome] }}</p>
    <ApprovalDecisionForm
      :subject="subject"
      :turn="openTurn"
      :decide="decide"
      @decided="handleDecided"
    />
  </div>
</template>
