<script setup lang="ts">
import { approvalMessages } from "~/messages/approvals";

/** Asks for an approval of a transition from the present status of the work item. */
const props = defineProps<{
  workspaceId: string;
  openItem: OpenWorkItem;
  item: WorkItem;
  /** Those that are loaded, to say early that one is in review already. */
  requests: readonly ApprovalRequest[];
  /** Whether the user may ask. Without that, the form keeps only what they entered. */
  canRequest: boolean;
  /** The status that the form begins with. */
  startStatusId?: string;
  request: (
    toStatusId: string,
    fromStatusId: string,
    steps?: ApprovalStepDefinition[],
  ) => Promise<void>;
}>();
const emit = defineEmits<{ closed: [] }>();

const messages = useMessages(approvalMessages);
const { explainRefusal } = useApprovalTexts();
const {
  effective,
  failure,
  reload: reloadWorkflow,
} = useWorkItemWorkflow(props.workspaceId, () => props.item);

const start = [startApprovalStep()];
const chosenId = ref(props.startStatusId ?? "");
const wasTried = ref(false);
/** Whether the work item got another status while something was chosen. */
const isStatusChanged = ref(false);
const isTargetRefused = ref(false);
/** What the user had chosen when the API refused the request. */
const refusedId = ref("");

const targets = computed(() => {
  const { statuses = [], transitions = [] } = effective.value?.workflow ?? {};
  const targetIds = transitions
    .filter(({ fromStatusId }) => fromStatusId === props.item.statusId)
    .map(({ toStatusId }) => toStatusId);
  return statuses.filter(({ id }) => targetIds.includes(id));
});
const target = computed(() => targets.value.find(({ id }) => id === chosenId.value));
const options = computed<Record<string, string>>(() => ({
  "": messages.value.create.choose,
  ...Object.fromEntries(targets.value.map(({ id, name }) => [id, name])),
}));
const isInReview = computed(() =>
  props.requests.some(
    ({ fromStatus, toStatus, submission }) =>
      submission.state === "pending" &&
      fromStatus.id === props.item.statusId &&
      toStatus.id === target.value?.id,
  ),
);

/** The approval that the chosen transition requires, if it requires one. */
const policy = computed(() =>
  findApprovalPolicy(effective.value?.workflow, {
    fromStatusId: props.item.statusId,
    toStatusId: chosenId.value,
  }),
);

const targetError = computed(() => {
  const { statusChanged, targetGone, alreadyOpen, chooseTarget } = messages.value.create;
  if (isStatusChanged.value) return statusChanged(props.item.status.name);
  if (isTargetRefused.value) return targetGone;
  if (isInReview.value) return alreadyOpen;
  return wasTried.value && !target.value ? chooseTarget : undefined;
});

// The same status can be reached from the new one too, but that is another transition.
watch(
  () => props.item.statusId,
  () => {
    if (!chosenId.value) return;
    chosenId.value = "";
    isStatusChanged.value = true;
  },
);

function choose(statusId: string): void {
  chosenId.value = statusId;
  isStatusChanged.value = false;
  isTargetRefused.value = false;
}

function checkTarget(): boolean {
  wasTried.value = true;
  return target.value !== undefined && !isInReview.value;
}

async function send(steps?: ApprovalStepDefinition[]): Promise<void> {
  const { value: sent } = target;
  if (!sent) return;
  try {
    await props.request(sent.id, props.item.statusId, steps);
  } catch (refusal) {
    refusedId.value = sent.id;
    if (rejectedFields(refusal).includes("toStatusId")) {
      await reloadWorkflow();
      isTargetRefused.value = true;
    }
    // The new status takes the choice away, which explains the refusal.
    if (isRefusal(refusal, "STATUS_CHANGED")) await props.openItem.reload();
    throw refusal;
  }
}

function explain(error: unknown): string | undefined {
  // The text beside the field says it, or the user chose something else since.
  if (targetError.value || chosenId.value !== refusedId.value) return undefined;
  return explainRefusal(error);
}
</script>

<template>
  <ApprovalStepsForm
    :workspace-id="workspaceId"
    :item-id="item.id"
    :start="start"
    :submit-label="messages.create.submit"
    :policy="policy"
    :has-other-input="chosenId !== '' && chosenId !== startStatusId"
    :check-others="checkTarget"
    :blocked="canRequest ? undefined : messages.create.forbidden"
    :send="send"
    :explain="explain"
    @closed="emit('closed')"
  >
    <LoadFailure v-if="failure && !effective" :error="failure" @retry="reloadWorkflow" />
    <p v-else-if="!effective" role="status" class="text-muted-foreground">
      {{ messages.create.loading }}
    </p>
    <p v-else-if="targets.length === 0">
      {{ messages.create.noTransitions(item.status.name) }}
    </p>
    <SelectField
      v-else
      :model-value="target?.id ?? ''"
      :name="messages.create.target(item.status.name)"
      :options="options"
      :error="targetError"
      class="max-w-xs"
      @update:model-value="choose"
    />
  </ApprovalStepsForm>
</template>
