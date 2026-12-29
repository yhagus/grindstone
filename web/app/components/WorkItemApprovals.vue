<script setup lang="ts">
import type { components } from "~/generated/api";
import { approvalMessages } from "~/messages/approvals";

/**
 * The approval requests of the open work item. `?approval=<ID>` in the address leads to one of them, whichever page
 * of the list it is on. `?approvalFor=<ID>` leads to what the next status with that ID needs: the request that is
 * there, or the form for one.
 */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  openItem: OpenWorkItem;
  item: WorkItem;
}>();

const route = useRoute();
const messages = useMessages(approvalMessages);
const { explainRefusal } = useApprovalTexts();
const section = useTemplateRef("section");
const frame = useTemplateRef("frame");
const askButton = useTemplateRef("askButton");

const linkedId = computed(() => {
  const { approval } = route.query;
  return typeof approval === "string" && approval ? approval.toLowerCase() : undefined;
});
const { requests, failure, canRequest, isLinkBroken, hasEarlier, loadEarlier, reload, change } =
  useApprovalRequests(
    props.workspace.id,
    () => props.item,
    () => linkedId.value,
  );
const { effective, reload: reloadWorkflow } = useWorkItemWorkflow(
  props.workspace.id,
  () => props.item,
);
const { outcome, problem, announce, runForButton } = useSectionOutcome<ApprovalOutcome>(
  frame,
  explainRefusal,
);

const isAsking = ref(false);
/** The next status that the form begins with, for a user who was led to it. */
const suggestedStatusId = ref<string>();
/** The request that the user was led to without its ID in the address. */
const foundId = ref<string>();
/** Whether the user was led here to ask, and may not. */
const cannotAsk = ref(false);
watch(canRequest, () => {
  cannotAsk.value = false;
});

/** Sends a change, and learns what the transition requires now when the API expected other steps. */
async function changeRequest(
  send: (calls: ApprovalCalls) => Promise<ApprovalRequest>,
): Promise<void> {
  try {
    await change(send);
  } catch (refusal) {
    if (rejectedFields(refusal).includes("steps")) await reloadWorkflow();
    throw refusal;
  }
}

function findPolicy({ fromStatus, toStatus }: ApprovalRequest): ApprovalPolicy | undefined {
  return findApprovalPolicy(effective.value?.workflow, {
    fromStatusId: fromStatus.id,
    toStatusId: toStatus.id,
  });
}

function canMove({ fromStatus, toStatus }: ApprovalRequest): boolean {
  return (
    props.item.statusId === fromStatus.id &&
    props.openItem.transitions.value.some(({ toStatusId }) => toStatusId === toStatus.id)
  );
}

/** Reads the outcome out, also when it is the same as before, and keeps the focus in the section. */
async function finish(result: ApprovalOutcome): Promise<void> {
  announce(undefined);
  await nextTick();
  announce(result);
  if (document.activeElement === document.body) frame.value?.focus({ preventScroll: true });
}

async function request(
  toStatusId: string,
  fromStatusId: string,
  steps?: ApprovalStepDefinition[],
): Promise<void> {
  await changeRequest((calls) => calls.create({ fromStatusId, toStatusId, steps }));
  isAsking.value = false;
  await finish("requested");
}

function startAsking(toStatusId?: string): void {
  suggestedStatusId.value = toStatusId;
  isAsking.value = true;
}

async function stopAsking(): Promise<void> {
  isAsking.value = false;
  await nextTick();
  askButton.value?.querySelector("button")?.focus();
}

/** The linked request that the page already led to, so that no later answer does it again. */
let shownLink: string | undefined;
watch(
  [linkedId, requests],
  async ([id, shown]) => {
    if (!id) shownLink = undefined;
    if (!id || id === shownLink || !shown?.some((each) => each.id === id)) return;
    shownLink = id;
    await section.value?.reveal();
    showCard(id);
  },
  { flush: "post" },
);

function showCard(requestId: string): void {
  const name = CSS.escape(requestId);
  const card = frame.value?.querySelector<HTMLElement>(`[data-approval-id="${name}"]`);
  card?.focus({ preventScroll: true });
  card?.scrollIntoView({ block: "start" });
}

/** The next status whose approval somebody wants to see, until the requests are there. */
const wantedStatusId = ref<string>();
props.openItem.registerSectionControls("approvals", (toStatusId) => {
  wantedStatusId.value = toStatusId;
});
watch(
  () => route.query.approvalFor,
  (toStatusId) => {
    if (typeof toStatusId === "string" && toStatusId) {
      wantedStatusId.value = toStatusId.toLowerCase();
    }
  },
  { immediate: true },
);
watch(
  [wantedStatusId, requests],
  async ([toStatusId, shown]) => {
    if (!toStatusId || !shown) return;
    wantedStatusId.value = undefined;
    foundId.value = findRequiredRequest(shown, {
      fromStatusId: props.item.statusId,
      toStatusId,
    })?.id;
    cannotAsk.value = !foundId.value && !isAsking.value && !canRequest.value;
    if (!foundId.value && !isAsking.value && canRequest.value) startAsking(toStatusId);
    await section.value?.reveal();
    if (foundId.value) return showCard(foundId.value);
    frame.value?.scrollIntoView({ block: "start" });
    const target = isAsking.value ? frame.value?.querySelector("select") : undefined;
    (target ?? frame.value)?.focus({ preventScroll: true });
  },
  { immediate: true, flush: "post" },
);
</script>

<template>
  <WorkItemSection
    ref="section"
    :workspace-id="workspace.id"
    name="approvals"
    :title="messages.title"
  >
    <div
      ref="frame"
      role="group"
      :aria-label="messages.title"
      tabindex="-1"
      class="scroll-mt-28 space-y-4 text-sm outline-none"
    >
      <p class="text-muted-foreground">{{ messages.detail }}</p>
      <!-- It stays without the right to ask, so that nobody loses their input without a word. -->
      <ApprovalRequestForm
        v-if="isAsking"
        :workspace-id="workspace.id"
        :open-item="openItem"
        :item="item"
        :requests="requests ?? []"
        :can-request="canRequest"
        :start-status-id="suggestedStatusId"
        :request="request"
        @closed="stopAsking"
      />
      <span v-else-if="canRequest" ref="askButton" class="inline-flex">
        <Button type="button" variant="outline" class="touch-target" @click="startAsking()">
          {{ messages.create.open }}
        </Button>
      </span>
      <p v-if="cannotAsk" role="status">{{ messages.create.askSomebody }}</p>
      <p v-if="isLinkBroken" role="status" class="text-muted-foreground">
        {{ messages.linkBroken }}
      </p>
      <p role="status" class="empty:hidden">{{ outcome && messages.outcome[outcome] }}</p>
      <p v-if="problem" role="alert" class="text-destructive">{{ problem }}</p>

      <LoadFailure v-if="failure" :error="failure" @retry="reload" />
      <p v-else-if="!requests" role="status" class="text-muted-foreground">
        {{ messages.loading }}
      </p>
      <p v-else-if="requests.length === 0" class="text-muted-foreground">{{ messages.none }}</p>
      <ul v-else :aria-label="messages.title" class="space-y-3">
        <li v-for="each in requests" :key="each.id">
          <ApprovalRequestCard
            :workspace-id="workspace.id"
            :item-id="item.id"
            :request="each"
            :is-linked="each.id === linkedId || each.id === foundId"
            :policy="findPolicy(each)"
            :can-move="canMove(each)"
            :change="changeRequest"
            :run-for-button="runForButton"
            @done="finish"
          />
        </li>
      </ul>
      <LoadMoreButton v-if="hasEarlier" :label="messages.earlier" :load="loadEarlier" />
    </div>
  </WorkItemSection>
</template>
