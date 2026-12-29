<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import type { components } from "~/generated/api";
import { transitionCheckMessages } from "~/messages/transitionChecks";
import { transitionRequirementMessages } from "~/messages/transitionRequirements";

/**
 * Checks a transition of the workflow with a work item that exists only here. The address can choose the
 * transition with `from` and `to`, and a list with `list`.
 */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  workflow: Workflow;
  reload: () => Promise<void>;
}>();

interface ShownCheck {
  check: TransitionCheck;
  isConfirmed: boolean;
  approvalOf?: { itemKey: string; toStatusId: string };
  /** What was judged, to tell when the page describes something else by now. */
  situation: string;
}

const route = useRoute();
const messages = useMessages(transitionCheckMessages);
const requirementTexts = useMessages(transitionRequirementMessages);
const { describeApiError } = useApiErrorMessages();
const { namePlace } = useTreeNames();
const { tree } = useWorkspaceTree();
const { canRead: canReadWorkflows, isDecided } = useWorkflowReading(() => props.workspace);
const { checkTransition } = useWorkflowRequests(props.workspace.id);
useHead({ title: () => messages.value.titleOf(props.workflow.name) });

const transitionTitleId = useId();
const itemTitleId = useId();
const resultTitleId = useId();
const form = useTemplateRef("form");
const outcome = useTemplateRef("outcome");

function readQuery(name: string): string {
  const value = route.query[name];
  return typeof value === "string" ? value.toLowerCase() : "";
}

const chosenEnds = shallowRef<TransitionEnds>({
  fromStatusId: readQuery("from"),
  toStatusId: readQuery("to"),
});
/** What the user chose, without a status that is gone. */
const ends = computed<TransitionEnds>({
  get: () => ({
    fromStatusId: findStatus(chosenEnds.value.fromStatusId)?.id ?? "",
    toStatusId: findStatus(chosenEnds.value.toStatusId)?.id ?? "",
  }),
  set: (chosen) => {
    chosenEnds.value = chosen;
  },
});
const listId = ref(readQuery("list"));
const item = shallowRef(EMPTY_ITEM);
/** The stored work item whose approval counts. */
const approvedIds = ref<readonly string[]>([]);
const approvedItem = shallowRef<WorkItem>();

const {
  checked,
  isOtherWorkflow,
  failure: listFailure,
  reload: reloadList,
} = useCheckedWorkflow(props.workspace.id, () => props.workflow, listId);

const listOptions = computed<Record<string, string>>(() => {
  const known = tree.value;
  // A list that follows its project may have this workflow too. Only the API knows.
  const lists = (known ? listEntries(known) : []).filter(
    (entry) =>
      isReachedNode(entry) &&
      entry.kind === "list" &&
      (entry.id === listId.value || ["", props.workflow.id].includes(entry.workflowId)),
  );
  const names = known ? lists.map((list) => [list.id, namePlace(known, list)]) : [];
  const { noList, listGone } = messages.value;
  return {
    // Whoever may not read the workflows can only check in a list.
    ...(canReadWorkflows.value || !isDecided.value ? { "": noList } : {}),
    ...(listId.value ? { [listId.value]: listGone } : {}),
    ...Object.fromEntries(names),
  };
});

const requirements = computed(
  () => (checked.value && findTransition(checked.value, ends.value)?.requirements) ?? [],
);
const needsApproval = computed(() => requirements.value.some(({ kind }) => kind === "approval"));
const hasBothEnds = computed(() => Boolean(ends.value.fromStatusId && ends.value.toStatusId));
const hasChildren = computed(() => {
  const from = findStatus(ends.value.fromStatusId);
  const to = findStatus(ends.value.toStatusId);
  return Boolean(from && to && countsChildren(from, to, requirements.value));
});

const proposed = computed<ProposedTransition | undefined>(() => {
  if (!checked.value || !hasBothEnds.value) return undefined;
  const children = item.value.children.map(({ title, statusId }, index) => ({
    title: title.trim() || messages.value.children.item(index + 1),
    statusId,
  }));
  return {
    ...ends.value,
    listId: listId.value || undefined,
    itemId: needsApproval.value ? approvedIds.value[0] : undefined,
    item: toCheckedItem(item.value, requirements.value, hasChildren.value ? children : undefined),
  };
});
const situation = computed(() => JSON.stringify([proposed.value, checked.value?.updatedAt]));

const isIncomplete = ref(false);
const isChecking = ref(false);
const error = shallowRef<unknown>();
/** Whether `error` is about a confirmation. It then stands beside the result that was to be confirmed. */
const hasConfirmationFailed = ref(false);
const shown = shallowRef<ShownCheck>();
const isOutdated = computed(
  () => shown.value !== undefined && shown.value.situation !== situation.value,
);
const canConfirm = computed(
  () => shown.value?.check.outcome === "confirmation_required" && !isOutdated.value,
);

const problem = computed(() => {
  if (!error.value) return undefined;
  if (isRefusal(error.value, "NOT_FOUND")) return messages.value.gone;
  const rejected = rejectedFields(error.value);
  if (rejected.includes("listId")) return messages.value.listOther;
  if (rejected.some((field) => /statusId$/i.test(field))) return messages.value.statusGone;
  return rejected.length > 0 ? messages.value.invalid : describeApiError(error.value);
});
/** For readers of screens, who do not see that the result appears or changes. */
const announcement = computed(() => {
  if (isChecking.value) return messages.value.submitting;
  if (!shown.value) return "";
  if (isOutdated.value) return messages.value.outdated;
  // The failed confirmation is read out itself.
  if (error.value) return "";
  const { check } = shown.value;
  const missing = check.requirements.filter(({ isMet }) => !isMet).length;
  return messages.value.announced(requirementTexts.value.outcome.titles[check.outcome], missing);
});

function findStatus(statusId: string): WorkflowStatus | undefined {
  return props.workflow.statuses.find(({ id }) => id === statusId);
}

async function runCheck(isConfirmed: boolean): Promise<void> {
  if (!proposed.value || isChecking.value) return;
  const judged = situation.value;
  const { itemId, toStatusId } = proposed.value;
  const { id, key: itemKey } = approvedItem.value ?? {};
  const approvalOf = itemId && itemId === id && itemKey ? { itemKey, toStatusId } : undefined;
  isChecking.value = true;
  error.value = undefined;
  try {
    const answer = await checkTransition(props.workflow.id, {
      ...proposed.value,
      confirmed: isConfirmed,
    });
    shown.value = { check: answer, isConfirmed, situation: judged, approvalOf };
  } catch (failure) {
    // The user can try the confirmation again.
    if (!isConfirmed) shown.value = undefined;
    hasConfirmationFailed.value = isConfirmed;
    error.value = failure;
    // The workflow, one of its statuses or the list is not what the page shows.
    if (isRefusal(failure, "VALIDATION_FAILED") || isRefusal(failure, "NOT_FOUND")) {
      await Promise.all([props.reload(), reloadList()]);
    }
  } finally {
    isChecking.value = false;
  }
}

async function handleSubmit(): Promise<void> {
  isIncomplete.value = !hasBothEnds.value;
  if (!isIncomplete.value) return runCheck(false);
  await nextTick();
  form.value?.querySelector<HTMLElement>("[aria-invalid='true']")?.focus();
}

async function handleConfirm(): Promise<void> {
  await runCheck(true);
  await nextTick();
  // The button that had the focus is gone, unless the confirmation failed.
  if (!canConfirm.value) outcome.value?.focus();
}
</script>

<template>
  <div class="max-w-3xl space-y-8">
    <PageHeading
      :title="messages.title"
      :detail="messages.detail(workflow.name)"
      class="wrap-anywhere"
    >
      <p class="text-sm">{{ messages.notStored }}</p>
    </PageHeading>

    <p v-if="workflow.statuses.length < 2">{{ messages.tooFewStatuses }}</p>
    <template v-else>
      <form ref="form" class="space-y-8" novalidate @submit.prevent="handleSubmit">
        <section :aria-labelledby="transitionTitleId" class="space-y-4">
          <h2 :id="transitionTitleId" class="text-xl font-semibold">{{ messages.transition }}</h2>
          <TransitionEndFields
            v-model="ends"
            :statuses="workflow.statuses"
            :shows-missing="isIncomplete"
          />
          <SelectField
            v-model="listId"
            :name="messages.list"
            :options="listOptions"
            :hint="listId ? messages.listHint : undefined"
            :error="isOtherWorkflow ? messages.listOther : undefined"
          />
        </section>

        <section :aria-labelledby="itemTitleId" class="space-y-4">
          <div class="space-y-1">
            <h2 :id="itemTitleId" class="text-xl font-semibold">{{ messages.item }}</h2>
            <p class="text-sm text-muted-foreground">
              {{ hasBothEnds ? messages.itemDetail : messages.itemUnknown }}
            </p>
          </div>
          <LoadFailure v-if="listFailure" :error="listFailure" @retry="reloadList" />
          <CheckedItemFields
            v-else-if="checked && hasBothEnds"
            v-model="item"
            :workspace-id="workspace.id"
            :requirements="requirements"
            :statuses="workflow.statuses"
            :has-children="hasChildren"
          />
          <p
            v-else-if="!checked && !isOtherWorkflow"
            role="status"
            class="text-sm text-muted-foreground"
          >
            {{ messages.listLoading }}
          </p>
          <div v-if="needsApproval" class="max-w-xl space-y-3 text-sm">
            <h3 class="font-medium">{{ messages.approval.title }}</h3>
            <p class="text-muted-foreground">{{ messages.approval.detail }}</p>
            <WorkItemPicker
              v-model="approvedIds"
              :workspace-id="workspace.id"
              :label="messages.approval.item"
              :most="1"
              @chosen="approvedItem = $event"
            />
          </div>
        </section>

        <div class="space-y-4">
          <Alert v-if="problem && !hasConfirmationFailed" variant="destructive">
            <CircleAlert aria-hidden="true" />
            <AlertDescription>{{ problem }}</AlertDescription>
          </Alert>
          <Button
            type="submit"
            class="touch-target aria-disabled:opacity-50"
            :aria-disabled="isChecking || !checked"
          >
            {{ isChecking ? messages.submitting : messages.submit }}
          </Button>
        </div>
      </form>

      <p role="status" class="sr-only">{{ announcement }}</p>
      <section
        v-if="shown"
        :aria-labelledby="resultTitleId"
        class="space-y-4 rounded-md border p-4"
        :class="{ 'border-dashed': isOutdated }"
      >
        <div class="flex flex-wrap items-center justify-between gap-2">
          <h2 :id="resultTitleId" class="text-xl font-semibold">{{ messages.result }}</h2>
          <span
            v-if="isOutdated"
            class="rounded-md bg-secondary px-2 py-1 text-xs font-medium text-secondary-foreground"
          >
            {{ messages.outdatedMark }}
          </span>
        </div>
        <p v-if="isOutdated" class="text-sm font-medium">{{ messages.outdated }}</p>
        <TransitionOutcome
          ref="outcome"
          :workspace-id="workspace.id"
          :check="shown.check"
          :is-confirmed="shown.isConfirmed"
          :approval-of="shown.approvalOf"
        />
        <Alert v-if="problem && hasConfirmationFailed" variant="destructive">
          <CircleAlert aria-hidden="true" />
          <AlertDescription>{{ problem }}</AlertDescription>
        </Alert>
        <div v-if="canConfirm" class="space-y-3 border-t pt-4 text-sm">
          <p>{{ messages.confirmDetail }}</p>
          <Button
            type="button"
            class="h-auto touch-target whitespace-normal aria-disabled:opacity-50"
            :aria-disabled="isChecking"
            @click="handleConfirm"
          >
            {{ messages.confirm }}
          </Button>
        </div>
        <p class="text-sm text-muted-foreground">{{ messages.notStored }}</p>
      </section>
    </template>
  </div>
</template>
