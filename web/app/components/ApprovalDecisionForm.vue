<script setup lang="ts">
import { Check, X } from "@lucide/vue";

import { approvalMessages } from "~/messages/approvals";

/**
 * Lets a reviewer approve or reject, on the work item as in the inbox. A rejection needs a reason, which stays
 * after a refusal and also when somebody else ends the turn of the user. Keep it on the page without a `turn` too.
 */
const props = defineProps<{
  /** Tells the buttons from those of other requests. */
  subject: string;
  /** What the user has to decide now, if anything. */
  turn?: ApprovalTurn;
  /** Ends once `turn` is the state after that, also after a refusal. */
  decide: (turn: ApprovalTurn, verdict: ApprovalVerdict) => Promise<void>;
}>();
const emit = defineEmits<{ decided: [decision: ApprovalVerdict["decision"]] }>();

const messages = useMessages(approvalMessages);
const { explainRefusal } = useApprovalTexts();
const frame = useTemplateRef("frame");

/** The step for which the user began to write a reason. */
const rejectedTurn = shallowRef<ApprovalTurn>();
const reason = ref("");
const wasTried = ref(false);
const isSending = ref(false);
const error = shallowRef<unknown>();

const hasReason = computed(() => reason.value.trim() !== "");
reportUnsavedEdits(hasReason);
/** While the decision is on its way, nobody knows whether the reason is lost. */
const isReasonLost = computed(() => hasReason.value && !props.turn && !isSending.value);
const reasonError = computed(() => {
  const { reasonMissing, reasonTooLong } = messages.value.decide;
  if (countCharacters(reason.value) > MOST_REASON_CHARACTERS) {
    return reasonTooLong(MOST_REASON_CHARACTERS);
  }
  return wasTried.value && !hasReason.value ? reasonMissing : undefined;
});
const problem = computed(() => {
  if (!error.value) return undefined;
  return isRefusal(error.value, "AUTH_FORBIDDEN")
    ? messages.value.refusals.notReviewer
    : explainRefusal(error.value);
});

// A later turn starts without the open form of this one.
watch(
  () => props.turn,
  (turn) => {
    if (!turn && !hasReason.value) clearReason();
  },
);

async function send(turn: ApprovalTurn, verdict: ApprovalVerdict): Promise<void> {
  if (isSending.value) return;
  isSending.value = true;
  error.value = undefined;
  try {
    await props.decide(turn, verdict);
    clearReason();
    emit("decided", verdict.decision);
  } catch (refusal) {
    error.value = refusal;
    await nextTick();
    // From now on, the reason is about the current state, which the user sees beside it.
    if (rejectedTurn.value) rejectedTurn.value = props.turn;
  } finally {
    isSending.value = false;
  }
  await nextTick();
  if (error.value && document.activeElement === document.body) frame.value?.focus();
}

async function startRejection(): Promise<void> {
  if (isSending.value) return;
  error.value = undefined;
  rejectedTurn.value = props.turn;
  await focusReason();
}

async function reject(): Promise<void> {
  wasTried.value = true;
  if (reasonError.value) return focusReason();
  // It is about what the user saw when they began to write.
  const turn = rejectedTurn.value ?? props.turn;
  if (turn) await send(turn, { decision: "rejected", reason: reason.value.trim() });
}

async function focusReason(): Promise<void> {
  await nextTick();
  frame.value?.querySelector("textarea")?.focus();
}

function clearReason(): void {
  rejectedTurn.value = undefined;
  reason.value = "";
  wasTried.value = false;
}

async function discard(): Promise<void> {
  if (isSending.value) return;
  clearReason();
  error.value = undefined;
  await nextTick();
  frame.value?.querySelector<HTMLElement>("[data-action='reject']")?.focus();
  if (document.activeElement === document.body) frame.value?.focus();
}
</script>

<template>
  <div ref="frame" tabindex="-1" class="space-y-3 outline-none empty:hidden">
    <LostInput
      v-if="isReasonLost"
      :detail="problem ?? messages.decide.over"
      :input="reason"
      :discard-label="messages.decide.discard"
      @discard="discard"
    />
    <template v-else>
      <p v-if="problem" role="alert" class="text-destructive">{{ problem }}</p>
      <form
        v-if="turn && (rejectedTurn || hasReason)"
        class="max-w-xl space-y-3"
        novalidate
        :aria-label="messages.decide.actionFor(messages.decide.reject, subject)"
        @submit.prevent="reject"
      >
        <TextAreaField
          v-model="reason"
          :label="messages.decide.reason"
          name="reason"
          :hint="messages.decide.reasonHint"
          :error="reasonError"
        />
        <div class="flex flex-wrap gap-2">
          <Button
            type="submit"
            variant="destructive"
            size="sm"
            class="touch-target aria-disabled:opacity-50"
            :aria-disabled="isSending"
          >
            {{ messages.decide.submitRejection }}
          </Button>
          <Button
            type="button"
            variant="outline"
            size="sm"
            class="touch-target aria-disabled:opacity-50"
            :aria-disabled="isSending"
            @click="discard"
          >
            {{ hasReason ? messages.decide.discard : messages.decide.cancel }}
          </Button>
        </div>
      </form>
      <div v-else-if="turn" class="flex flex-wrap gap-2">
        <Button
          type="button"
          size="sm"
          class="touch-target aria-disabled:opacity-50"
          :aria-label="messages.decide.actionFor(messages.decide.approve, subject)"
          :aria-disabled="isSending"
          @click="send(turn, { decision: 'approved' })"
        >
          <Check aria-hidden="true" />{{ messages.decide.approve }}
        </Button>
        <Button
          type="button"
          variant="outline"
          size="sm"
          data-action="reject"
          class="touch-target aria-disabled:opacity-50"
          :aria-label="messages.decide.actionFor(messages.decide.reject, subject)"
          :aria-disabled="isSending"
          @click="startRejection"
        >
          <X aria-hidden="true" />{{ messages.decide.reject }}
        </Button>
      </div>
    </template>
  </div>
</template>
