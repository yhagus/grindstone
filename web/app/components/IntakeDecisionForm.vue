<script setup lang="ts">
import { triageMessages } from "~/messages/triage";

/**
 * What a reviewer has to say for a decision about an intake request, such as a reason or the end of a snooze.
 * `send` throws when the API refuses it. The input then stays.
 */
const props = defineProps<{
  workspaceId: string;
  request: IntakeRequest;
  kind: DecidedKind;
  send: (decision: Omit<IntakeDecision, "updatedAt">) => Promise<void>;
  /** Whether the decision is no longer possible. The input stays to be read. */
  isLocked: boolean;
}>();
const emit = defineEmits<{ cancelled: [] }>();

const messages = useMessages(triageMessages);
const { describeApiError } = useApiErrorMessages();

const message = ref("");
const snoozedUntil = ref("");
const originalKind = ref<"request" | "item">("request");
const requestId = ref("");
const itemIds = ref<readonly string[]>([]);
/** Whether the user tried to send what is not complete. */
const wasTried = ref(false);
reportUnsavedEdits(
  computed(() =>
    Boolean(message.value.trim() || snoozedUntil.value || requestId.value || itemIds.value.length),
  ),
);

const isQuestion = computed(() => props.kind === "needs_information");
const isMessageNeeded = computed(() => isQuestion.value || props.kind === "rejected");
const texts = computed(() => {
  const { decision } = messages.value;
  const { isAnonymous } = props.request;
  if (isQuestion.value) {
    const hint = isAnonymous ? decision.questionHintAnonymous : decision.questionHint;
    return { label: decision.question, hint };
  }
  const label = isMessageNeeded.value ? decision.reason : decision.reasonOptional;
  return { label, hint: isAnonymous ? decision.reasonHintAnonymous : decision.reasonHint };
});
const sendLabel = computed(() => {
  const { send } = messages.value.decision;
  return props.kind === "submitted" ? messages.value.review.steps.submitted : send[props.kind];
});

const messageError = computed(() => {
  const { questionMissing, reasonMissing, tooLong } = messages.value.decision;
  if (countCharacters(message.value) > MOST_INTAKE_MESSAGE_CHARACTERS) return tooLong;
  if (!wasTried.value || !isMessageNeeded.value || message.value.trim()) return undefined;
  return isQuestion.value ? questionMissing : reasonMissing;
});
const isMomentInvalid = ref(false);
watch(snoozedUntil, () => {
  isMomentInvalid.value = false;
});

const originalId = computed(() =>
  originalKind.value === "request" ? requestId.value : (itemIds.value[0] ?? ""),
);
/** Why the API did not take the chosen original. Another choice takes the text away. */
const refusedOriginal = shallowRef<{ id: string; text: "originalGone" | "cycle" }>();
const originalError = computed(() => {
  const { value: refused } = refusedOriginal;
  if (refused?.id && refused.id === originalId.value) return messages.value.decision[refused.text];
  const isMissing = wasTried.value && !originalId.value;
  return isMissing ? messages.value.decision.originalMissing : undefined;
});

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  if (props.isLocked) return;
  wasTried.value = true;
  const isSnooze = props.kind === "snoozed";
  isMomentInvalid.value = isSnooze && !(Date.parse(snoozedUntil.value) > Date.now());
  const isDuplicate = props.kind === "duplicate";
  if (messageError.value || isMomentInvalid.value || (isDuplicate && !originalId.value)) return;
  const originalField = originalKind.value === "request" ? "duplicateRequestId" : "duplicateItemId";
  try {
    await props.send({
      status: props.kind,
      message: message.value.trim() || undefined,
      ...(isSnooze && { snoozedUntil: snoozedUntil.value }),
      ...(isDuplicate && { [originalField]: originalId.value }),
    });
  } catch (refusal) {
    const rejected = rejectedFields(refusal);
    // The clock of the API can be ahead.
    isMomentInvalid.value = rejected.includes("snoozedUntil");
    if (isRefusal(refusal, "INTAKE_DUPLICATE_CYCLE")) {
      refusedOriginal.value = { id: originalId.value, text: "cycle" };
    } else if (rejected.includes(originalField)) {
      refusedOriginal.value = { id: originalId.value, text: "originalGone" };
    }
    throw refusal;
  }
});
const problem = computed(() => {
  const isBeside = isMomentInvalid.value || originalError.value || messageError.value;
  return error.value && !isBeside ? describeApiError(error.value) : undefined;
});

async function handleSubmit(event: Event): Promise<void> {
  const { currentTarget: form } = event;
  await submit(event);
  await nextTick();
  if (form instanceof HTMLFormElement) focusFirstInvalidField(form);
}
</script>

<template>
  <form class="max-w-xl space-y-5" novalidate @submit.prevent="handleSubmit">
    <p v-if="problem" role="alert" class="text-sm text-destructive">{{ problem }}</p>
    <template v-if="kind === 'snoozed'">
      <CustomFieldDateTime
        v-model="snoozedUntil"
        :label="messages.decision.moment"
        :error="isMomentInvalid ? messages.decision.momentInvalid : undefined"
      />
      <p class="text-sm text-muted-foreground">{{ messages.decision.snoozeDetail }}</p>
    </template>
    <template v-if="kind === 'duplicate'">
      <ChoiceGroup
        v-model="originalKind"
        :name="messages.decision.original"
        :options="messages.decision.originals"
      />
      <IntakeRequestPicker
        v-if="originalKind === 'request'"
        v-model="requestId"
        :workspace-id="workspaceId"
        :project-id="request.projectId"
        :left-out-id="request.id"
        :error="originalError"
      />
      <WorkItemPicker
        v-else
        v-model="itemIds"
        :workspace-id="workspaceId"
        :label="messages.decision.item"
        :most="1"
        :error="originalError"
      />
    </template>
    <TextAreaField
      v-model="message"
      name="message"
      :label="texts.label"
      :hint="texts.hint"
      :error="messageError"
    />
    <div class="flex flex-wrap gap-2">
      <Button
        type="submit"
        :variant="kind === 'rejected' ? 'destructive' : 'default'"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting || isLocked"
      >
        {{ isSubmitting ? messages.review.sending : sendLabel }}
      </Button>
      <Button type="button" variant="outline" class="touch-target" @click="emit('cancelled')">
        {{ isLocked ? messages.review.discard : messages.review.cancel }}
      </Button>
    </div>
  </form>
</template>
