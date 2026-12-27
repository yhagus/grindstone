<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { accessManagementMessages } from "~/messages/accessManagement";
import { workflowImpactMessages } from "~/messages/workflowImpact";

/**
 * Removes statuses from the open workflow. The user chooses them, sees what that touches and gives those
 * with work items a replacement. Nothing changes before the confirmation at the end.
 */
const props = defineProps<{
  workspaceId: string;
  workflow: Workflow;
  change: ChangeWorkflow;
  /** Loads the open workflow again. */
  reload: () => Promise<void>;
}>();

const messages = useMessages(workflowImpactMessages);
const common = useMessages(accessManagementMessages);
const { describeApiError } = useApiErrorMessages();
const { describeImpactRefusal } = useImpactRefusals();
const { previewRetirement, retireStatuses } = useWorkflowRequests(props.workspaceId);
const titleId = useId();
const idPrefix = useId();
const heading = useTemplateRef("heading");
const noticeLine = useTemplateRef("noticeLine");

const step = ref<"closed" | "choose" | "confirm">("closed");
const chosenIds = shallowRef<readonly string[]>([]);
const choices = shallowRef<ReplacementChoices>({});
/** The names of the statuses that were removed last. */
const removedNames = ref("");
/** Whether the workflow changed while the user was looking at the impact. */
const wasRefreshed = ref(false);
/** What had the focus before, such as the button beside a status. */
let opener: Element | null = null;

// Both follow the workflow, so a status that somebody else removed is neither chosen nor offered.
const retired = computed(() =>
  props.workflow.statuses.filter(({ id }) => chosenIds.value.includes(id)),
);
const staying = computed(() =>
  props.workflow.statuses.filter(({ id }) => !chosenIds.value.includes(id)),
);
const retiredNames = computed(() => retired.value.map(({ name }) => name).join(", "));

const {
  preview: impact,
  failure,
  isLoading,
  load,
  clear,
} = useImpactPreview(async () => {
  try {
    return await previewRetirement(
      props.workflow.id,
      retired.value.map(({ id }) => id),
    );
  } catch (refusal) {
    // One of them is gone. The current workflow then starts another preview without it.
    if (rejectedFields(refusal).includes("statusIds")) await props.reload();
    throw refusal;
  }
});
const hasItems = computed(
  () => impact.value !== undefined && listOccupiedStatuses(impact.value).length > 0,
);
const canConfirm = computed(
  () =>
    impact.value !== undefined &&
    !isLoading.value &&
    hasEveryReplacement(impact.value, staying.value, choices.value),
);
reportUnsavedEdits(
  computed(() => step.value === "confirm" && Object.values(choices.value).some(Boolean)),
);

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  if (!canConfirm.value || !impact.value) return;
  const { impactRevision } = impact.value;
  const names = retiredNames.value;
  const replacements = listReplacements(impact.value, staying.value, choices.value);
  const statuses = retired.value.map(({ id }) => ({
    statusId: id,
    replacementId: replacements.find(({ statusId }) => statusId === id)?.replacementId,
  }));
  wasRefreshed.value = false;
  try {
    await props.change((current) => retireStatuses(current, impactRevision, statuses));
  } catch (refusal) {
    if (isRefusal(refusal, "WORKFLOW_CHANGED") || isImpactRefusal(refusal)) await checkAgain();
    throw refusal;
  }
  reset();
  removedNames.value = names;
  await nextTick();
  // The button that had the focus is gone.
  noticeLine.value?.focus();
});
const problem = computed(() => {
  const { changedMeanwhile, refreshed } = messages.value.retirement;
  if (isRefusal(error.value, "WORKFLOW_CHANGED")) return changedMeanwhile;
  if (error.value) return describeImpactRefusal(error.value) ?? describeApiError(error.value);
  return wasRefreshed.value ? refreshed : undefined;
});

watch(
  () => props.workflow.updatedAt,
  () => {
    // The submission takes care of its own changes and refusals.
    if (step.value !== "confirm" || isSubmitting.value) return;
    wasRefreshed.value = true;
    void checkAgain();
  },
);

/** Loads the impact again for the chosen statuses that are left. */
async function checkAgain(): Promise<void> {
  if (retired.value.length > 0) return load();
  clear();
  await showStep("choose");
}

async function showStep(next: "choose" | "confirm"): Promise<void> {
  step.value = next;
  await nextTick();
  heading.value?.focus();
}

/** Starts a removal, or adds `statusId` to the one that is open. */
async function open(statusId?: string): Promise<void> {
  if (isSubmitting.value) return;
  if (step.value === "closed") opener = document.activeElement;
  removedNames.value = "";
  if (!statusId) return showStep("choose");
  chosenIds.value = [...chosenIds.value, statusId];
  await showImpact();
}

async function showImpact(): Promise<void> {
  if (retired.value.length === 0) return;
  forgetProblem();
  clear();
  void load();
  await showStep("confirm");
}

async function changeChoice(): Promise<void> {
  if (isSubmitting.value) return;
  forgetProblem();
  await showStep("choose");
}

async function cancel(): Promise<void> {
  if (isSubmitting.value) return;
  reset();
  await nextTick();
  if (opener instanceof HTMLElement && opener.isConnected) opener.focus();
  else heading.value?.focus();
}

function reset(): void {
  step.value = "closed";
  chosenIds.value = [];
  choices.value = {};
  forgetProblem();
  clear();
}

function forgetProblem(): void {
  error.value = undefined;
  wasRefreshed.value = false;
}

function choose(statusId: string, isChosen: boolean): void {
  const others = chosenIds.value.filter((id) => id !== statusId);
  chosenIds.value = isChosen ? [...others, statusId] : others;
}

defineExpose({ open });
</script>

<template>
  <section
    v-if="workflow.statuses.length > 0 || step !== 'closed' || removedNames"
    :aria-labelledby="titleId"
    class="max-w-2xl space-y-4"
  >
    <div class="space-y-1">
      <h3 :id="titleId" ref="heading" tabindex="-1" class="font-semibold wrap-anywhere">
        {{
          step === "confirm"
            ? messages.retirement.confirmTitle(retiredNames)
            : messages.retirement.title
        }}
      </h3>
      <p class="text-sm text-muted-foreground">{{ messages.retirement.detail }}</p>
    </div>
    <p
      ref="noticeLine"
      role="status"
      tabindex="-1"
      :class="removedNames ? 'text-sm wrap-anywhere' : 'sr-only'"
    >
      {{ removedNames && messages.retirement.done(removedNames) }}
    </p>
    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>

    <Button
      v-if="step === 'closed' && workflow.statuses.length > 0"
      type="button"
      variant="outline"
      class="touch-target"
      @click="open()"
    >
      {{ messages.retirement.start }}
    </Button>

    <form
      v-else-if="step === 'choose'"
      class="space-y-4 rounded-md border p-4"
      novalidate
      @submit.prevent="showImpact"
    >
      <div role="group" :aria-labelledby="`${idPrefix}-choose`" class="space-y-3 max-md:space-y-0">
        <p :id="`${idPrefix}-choose`" class="text-sm font-medium">
          {{ messages.retirement.choose }}
        </p>
        <div v-for="status in workflow.statuses" :key="status.id" class="flex items-center gap-2">
          <Checkbox
            :id="`${idPrefix}-${status.id}`"
            :model-value="chosenIds.includes(status.id)"
            @update:model-value="choose(status.id, $event)"
          />
          <Label
            :for="`${idPrefix}-${status.id}`"
            class="touch-target min-w-0 font-normal wrap-anywhere"
          >
            <ColorMark :color="status.color" />
            {{ status.name }}
          </Label>
        </div>
      </div>
      <div class="flex flex-wrap gap-2">
        <Button
          type="submit"
          class="touch-target aria-disabled:opacity-50"
          :aria-disabled="retired.length === 0"
        >
          {{ messages.retirement.showImpact }}
        </Button>
        <Button type="button" variant="outline" class="touch-target" @click="cancel">
          {{ common.cancel }}
        </Button>
      </div>
    </form>

    <form
      v-else-if="step === 'confirm'"
      class="space-y-5 rounded-md border p-4"
      novalidate
      @submit.prevent="submit"
    >
      <p v-if="isLoading" role="status" class="text-sm text-muted-foreground">
        {{ messages.impact.loading }}
      </p>
      <LoadFailure v-if="failure" :error="failure" @retry="load" />
      <template v-if="impact">
        <WorkflowImpactSummary :impact="impact" :staying="staying" can-see-roles />
        <Alert v-if="hasItems && staying.length === 0" variant="destructive">
          <CircleAlert aria-hidden="true" />
          <AlertDescription>{{ messages.retirement.noneStays }}</AlertDescription>
        </Alert>
        <StatusReplacementFields
          v-else-if="hasItems"
          v-model="choices"
          :impact="impact"
          :offered="staying"
        />
        <p v-else class="text-sm">{{ messages.replacements.unneeded }}</p>
        <p class="text-sm">{{ messages.retirement.unsavedEdits }}</p>
      </template>
      <div class="flex flex-wrap gap-2">
        <Button
          type="submit"
          variant="destructive"
          class="touch-target aria-disabled:opacity-50"
          :aria-disabled="isSubmitting || !canConfirm"
        >
          {{
            isSubmitting
              ? messages.retirement.submitting
              : messages.retirement.submit(retired.length)
          }}
        </Button>
        <Button
          type="button"
          variant="outline"
          class="touch-target aria-disabled:opacity-50"
          :aria-disabled="isSubmitting"
          @click="changeChoice"
        >
          {{ messages.retirement.changeChoice }}
        </Button>
        <Button
          type="button"
          variant="outline"
          class="touch-target aria-disabled:opacity-50"
          :aria-disabled="isSubmitting"
          @click="cancel"
        >
          {{ common.cancel }}
        </Button>
      </div>
    </form>
  </section>
</template>
