<script setup lang="ts">
import type { components } from "~/generated/api";
import { approvalMessages } from "~/messages/approvals";

/**
 * The approval requests of the open work item. `?approval=<ID>` in the address leads to one of them, whichever page
 * of the list it is on.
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
const { outcome, problem, announce, runForButton } = useSectionOutcome<ApprovalOutcome>(
  frame,
  explainRefusal,
);

const isAsking = ref(false);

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
  steps: ApprovalStepDefinition[],
): Promise<void> {
  await change((calls) => calls.create({ fromStatusId, toStatusId, steps }));
  isAsking.value = false;
  await finish("requested");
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
    const card = frame.value?.querySelector<HTMLElement>(`[data-approval-id="${CSS.escape(id)}"]`);
    card?.focus({ preventScroll: true });
    card?.scrollIntoView({ block: "start" });
  },
  { flush: "post" },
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
      class="space-y-4 text-sm outline-none"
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
        :request="request"
        @closed="stopAsking"
      />
      <span v-else-if="canRequest" ref="askButton" class="inline-flex">
        <Button type="button" variant="outline" class="touch-target" @click="isAsking = true">
          {{ messages.create.open }}
        </Button>
      </span>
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
            :is-linked="each.id === linkedId"
            :change="change"
            :run-for-button="runForButton"
            @done="finish"
          />
        </li>
      </ul>
      <LoadMoreButton v-if="hasEarlier" :label="messages.earlier" :load="loadEarlier" />
    </div>
  </WorkItemSection>
</template>
