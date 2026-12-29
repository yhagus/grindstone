<script setup lang="ts">
import { CircleAlert, TriangleAlert } from "@lucide/vue";

import { transitionRequirementMessages } from "~/messages/transitionRequirements";
import { workItemMessages } from "~/messages/workItems";
import { workItemStatusMessages } from "~/messages/workItemStatus";

/**
 * The status of the open work item, with the moves that the user may make. It explains a refused move and
 * leads to what is missing. The choice stays, so that the user can try again.
 */
const props = defineProps<{
  workspaceId: string;
  openItem: OpenWorkItem;
  item: WorkItem;
  /** A move that was refused elsewhere, such as on a Board, to go on with. */
  attempt?: StatusAttempt;
}>();

/** A move that did not happen, and the status that the work item had after it. */
interface RefusedMove {
  error: unknown;
  statusId: string;
}

const messages = useMessages(workItemStatusMessages);
const itemTexts = useMessages(workItemMessages);
const requirementTexts = useMessages(transitionRequirementMessages);
const { describeApiError } = useApiErrorMessages();
const { describeRequirement } = useRequirementTexts(props.workspaceId);
const { nameFields } = useApprovalTexts();
const { relationships, canEdit: canLink } = useWorkItemRelationships(
  props.workspaceId,
  props.openItem,
  props.item.id,
);
const { subItems } = useSubItems(props.workspaceId, props.item.id);
const { transitions } = props.openItem;
const { effective, failure, reload } = useWorkItemWorkflow(props.workspaceId, () => props.item);
const frame = useTemplateRef("frame");
const notice = useTemplateRef("notice");

const targets = computed(() => {
  const ids = transitions.value.map(({ toStatusId }) => toStatusId);
  return effective.value?.workflow?.statuses.filter(({ id }) => ids.includes(id)) ?? [];
});
const options = computed<Record<string, string>>(() => ({
  "": messages.value.choose,
  ...Object.fromEntries(targets.value.map(({ id, name }) => [id, name])),
}));

const chosenId = ref(props.attempt?.statusId ?? "");
/** The chosen status, as long as the user may still move the work item there. */
const target = computed(() => targets.value.find(({ id }) => id === chosenId.value));
const isMoving = ref(false);
const refused = shallowRef<RefusedMove | undefined>(
  props.attempt && { error: props.attempt.error, statusId: props.item.statusId },
);
/** Why the last move did not happen, until the work item is in another status. */
const refusal = computed(() =>
  refused.value?.statusId === props.item.statusId ? refused.value.error : undefined,
);

const refusedRequirements = computed(() => readUnmetRequirements(refusal.value));
const lackingApproval = computed((): TransitionEnds | undefined =>
  refused.value && refusedRequirements.value.some(({ kind }) => kind === "approval")
    ? { fromStatusId: refused.value.statusId, toStatusId: chosenId.value }
    : undefined,
);
const approvalProgress = useApprovalProgress(
  props.workspaceId,
  () => props.item,
  () => lackingApproval.value,
);
const unmet = computed(() =>
  target.value
    ? refusedRequirements.value.map((requirement) => {
        const current =
          requirement.kind === "approval" && approvalProgress.value
            ? { ...requirement, approvalState: approvalProgress.value }
            : requirement;
        return { ...current, isMet: isMetNow(current) };
      })
    : [],
);

/** The approval that the chosen move needs. */
const policy = computed(() =>
  findApprovalPolicy(effective.value?.workflow, {
    fromStatusId: props.item.statusId,
    toStatusId: target.value?.id ?? "",
  }),
);
const materialNames = computed(() => nameFields(policy.value?.materialFields ?? []));
/** Material fields with an edit that the move would save first, which ends the approval. */
const endangeringEdits = computed(() => {
  const { editedFields } = props.openItem;
  return (
    policy.value?.materialFields.filter(({ key }) => key && editedFields.value.includes(key)) ?? []
  );
});
const isAllMet = computed(() => unmet.value.length > 0 && unmet.value.every(({ isMet }) => isMet));
const isAsking = computed(
  () => target.value !== undefined && isRefusal(refusal.value, "TRANSITION_CONFIRMATION_REQUIRED"),
);
/** The sub-items that keep the work item from moving there, as far as they still do. */
const unfinished = computed(() => {
  const named = target.value && readUnfinishedSubItems(refusal.value);
  if (!named || areAllFinished(subItems.value)) return undefined;
  const current = keepUnfinished(named, subItems.value);
  return current.total + current.hiddenCount > 0 ? current : undefined;
});
/** What unfinished sub-items cause here, in the words of the page that checks a transition. */
const unfinishedEffect = computed(() => {
  const { unfinishedEffects, mandatory } = requirementTexts.value.outcome;
  if (isAsking.value) return unfinishedEffects.warn;
  return isFinishRequired(refusal.value) ? mandatory : unfinishedEffects.block;
});
/** Every other reason, in words. */
const problem = computed(() => {
  if (!refusal.value || unmet.value.length > 0 || isAsking.value) return undefined;
  const { statusChanged, itemChanged, forbidden } = messages.value;
  if (isRefusal(refusal.value, "STATUS_CHANGED")) return statusChanged(props.item.status.name);
  if (isRefusal(refusal.value, "WORK_ITEM_CHANGED")) return itemChanged;
  if (isRefusal(refusal.value, "WORK_ITEM_ARCHIVED")) return describeApiError(refusal.value);
  // Without the target, the reason of an earlier refusal no longer matters.
  if (isRefusal(refusal.value, "AUTH_FORBIDDEN") || !target.value) return forbidden;
  return describeApiError(refusal.value);
});

// A choice that nobody submitted looks like a move that happened.
const isChoicePending = computed(() => target.value !== undefined);
reportUnsavedEdits(isChoicePending);
// Only the user can submit it.
props.openItem.registerEdit(async () => {}, isChoicePending);

// The workflow can have got another status since it was loaded.
watch(transitions, () => {
  if (targets.value.length < transitions.value.length) void reload();
});

function choose(statusId: string): void {
  chosenId.value = statusId;
  refused.value = undefined;
}

async function move(isConfirmed: boolean): Promise<void> {
  if (!target.value || isMoving.value) return;
  isMoving.value = true;
  try {
    await props.openItem.move(target.value.id, isConfirmed);
    choose("");
  } catch (error) {
    refused.value = { error, statusId: props.openItem.item.value?.statusId ?? "" };
  } finally {
    isMoving.value = false;
  }
  await nextTick();
  (notice.value ?? frame.value)?.focus();
}

async function cancel(): Promise<void> {
  choose("");
  await nextTick();
  frame.value?.focus();
}

/** Whether the user can see that the work item has what the requirement asks for. */
function isMetNow(requirement: JudgedRequirement): boolean {
  if (requirement.kind === "approval") return requirement.approvalState === "met";
  if (requirement.kind === "relationship") {
    return hasRelationship(relationships.value, requirement.key);
  }
  if (requirement.kind === "children_finished") return areAllFinished(subItems.value);
  const key = findRequiredFieldKey(requirement);
  return key !== undefined && hasWorkItemValue(props.item, key);
}

/** Leads to the controls of what the requirement asks for, if the user can edit that here. */
function findRequiredControls(requirement: DescribedRequirement): (() => void) | undefined {
  if (requirement.kind === "relationship") {
    return canLink.value ? props.openItem.findSectionControls("relationships") : undefined;
  }
  const key = findRequiredFieldKey(requirement);
  return key === undefined ? undefined : props.openItem.findControls(key);
}

function showSubItems(): void {
  props.openItem.findSectionControls("sub_items")?.();
}

/** Leads to the approvals of the open work item, where they are on the page. */
const findApproval = computed(() => props.openItem.findSectionControls("approvals"));

/** Whether somebody still has to fill in a field or add a relationship. */
function isMissing(requirement: Partial<JudgedRequirement> & DescribedRequirement): boolean {
  const canBeAdded =
    requirement.kind === "relationship" || findRequiredFieldKey(requirement) !== undefined;
  return canBeAdded && !requirement.isMet;
}
</script>

<template>
  <div
    ref="frame"
    role="group"
    :aria-label="itemTexts.fields.status"
    tabindex="-1"
    class="space-y-3 text-sm outline-none"
  >
    <div class="space-y-1">
      <p class="font-medium">{{ itemTexts.fields.status }}</p>
      <WorkItemStatus :status="item.status" has-effect />
    </div>
    <LoadFailure
      v-if="transitions.length > 0 && !effective && failure"
      :error="failure"
      @retry="reload"
    />
    <form v-if="targets.length > 0" class="space-y-3" @submit.prevent="move(false)">
      <SelectField
        :model-value="target?.id ?? ''"
        :name="messages.target"
        :options="options"
        @update:model-value="choose"
      />
      <Alert v-if="endangeringEdits.length > 0" variant="warning">
        <TriangleAlert aria-hidden="true" />
        <AlertDescription>
          {{ messages.endsApproval(nameFields(endangeringEdits)) }}
        </AlertDescription>
      </Alert>
      <p v-else-if="policy" class="wrap-anywhere text-muted-foreground">
        {{ messages.needsApproval }}
        <template v-if="materialNames">{{ messages.endedBy(materialNames) }}</template>
      </p>
      <Button
        v-if="target && !isAsking"
        type="submit"
        size="sm"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isMoving"
      >
        {{ isMoving ? messages.submitting : messages.submit }}
      </Button>
    </form>

    <div
      v-if="isAsking && target"
      ref="notice"
      role="group"
      tabindex="-1"
      :aria-label="messages.confirm(target.name)"
      class="space-y-3 rounded-md border p-3 outline-none"
    >
      <p class="wrap-anywhere">{{ messages.confirm(target.name) }}</p>
      <UnfinishedSubItems
        v-if="unfinished"
        :unfinished="unfinished"
        :effect="unfinishedEffect"
        @show="showSubItems"
      />
      <div class="flex flex-wrap gap-2">
        <Button
          type="button"
          size="sm"
          class="touch-target aria-disabled:opacity-50"
          :aria-disabled="isMoving"
          @click="move(true)"
        >
          {{ messages.confirmSubmit }}
        </Button>
        <Button type="button" variant="outline" size="sm" class="touch-target" @click="cancel">
          {{ messages.cancel }}
        </Button>
      </div>
    </div>
    <div
      v-else-if="unmet.length > 0"
      ref="notice"
      role="alert"
      tabindex="-1"
      class="space-y-3 outline-none"
    >
      <p>{{ isAllMet ? messages.allMet : messages.unmet }}</p>
      <TransitionRequirementList
        v-slot="{ requirement }"
        :workspace-id="workspaceId"
        :requirements="unmet"
      >
        <template v-if="requirement.kind === 'approval' && !requirement.isMet && target">
          <Button
            v-if="findApproval"
            type="button"
            variant="outline"
            size="sm"
            class="touch-target"
            @click="findApproval(target.id)"
          >
            {{ requirementTexts.outcome.approvalLeads[requirement.approvalState ?? "missing"] }}
          </Button>
          <!-- The choice goes with it, so that nothing asks about it on the way. -->
          <RequiredApprovalLink
            v-else
            :item-key="item.key"
            :to-status-id="target.id"
            :state="requirement.approvalState"
            @click="choose('')"
          />
        </template>
        <template v-else-if="isMissing(requirement)">
          <Button
            v-if="findRequiredControls(requirement)"
            type="button"
            variant="outline"
            size="sm"
            class="touch-target"
            :aria-label="messages.fillInFor(describeRequirement(requirement))"
            @click="findRequiredControls(requirement)?.()"
          >
            {{ messages.fillIn }}
          </Button>
          <span v-else class="text-muted-foreground">{{ messages.cannotFillIn }}</span>
        </template>
      </TransitionRequirementList>
      <UnfinishedSubItems
        v-if="unfinished"
        :unfinished="unfinished"
        :effect="unfinishedEffect"
        @show="showSubItems"
      />
    </div>
    <Alert v-else-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>
        <p ref="notice" tabindex="-1" class="outline-none">{{ problem }}</p>
      </AlertDescription>
    </Alert>
  </div>
</template>
