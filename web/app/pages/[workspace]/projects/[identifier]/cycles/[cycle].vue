<script setup lang="ts">
import { buttonVariants } from "~/components/ui/button";
import type { components } from "~/generated/api";
import { commonMessages } from "~/messages/common";
import { cycleClosureMessages } from "~/messages/cycleClosure";
import { cycleReportMessages } from "~/messages/cycleReports";
import { cycleMessages } from "~/messages/cycles";
import { plannedItemMessages } from "~/messages/plannedItems";

const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  project: PlanningProject;
}>();
definePageMeta({ isOpenToPart: true });

const messages = useMessages(cycleMessages);
const closureTexts = useMessages(cycleClosureMessages);
const reportTexts = useMessages(cycleReportMessages);
const itemTexts = useMessages(plannedItemMessages);
const common = useMessages(commonMessages);
const { formatCalendarDate, formatDateTime } = useDates();
const { describeCycleRefusal } = useCycleRefusals();
const hasUnsavedEdits = collectUnsavedEdits();
const detailsId = useId();
const progressId = useId();

const cycleId = String(useRoute().params.cycle);
const {
  cycle,
  isUnavailable,
  failure,
  reload,
  show,
  load,
  change,
  start,
  close,
  transfer,
  remove,
  loadResults,
} = useCycle(props.workspace.id, props.project.id, cycleId);
const {
  report,
  failure: reportFailure,
  reload: reloadReport,
} = useCycleReport(props.workspace.id, props.project.id, cycleId);
const membership = useCycleMembership(props.workspace.id, props.project.id);
onScopeDispose(onTabReturn(() => void reloadAll()));

/** The numbers of the cycle and its report belong together. */
async function reloadAll(): Promise<void> {
  await Promise.all([reload(), reloadReport()]);
}

/** Whether a closure of the user's own is on its way. Its answer shows the cycle, and says what came of it. */
let isClosureSent = false;
useLiveWorkspace(props.workspace.id);
// The numbers change with every work item in the cycle, also with one that somebody else adds.
useLiveReload(
  props.workspace.id,
  async () => {
    if (!isClosureSent) await reloadAll();
  },
  { requests: 2, alsoAfter: "work_items" },
);

useHead({
  title: () => (isUnavailable.value ? messages.value.page.unavailable.title : cycle.value?.name),
});

const listPath = computed(() => `${toProjectPath(props.workspace.slug, props.project)}/cycles`);
const isClosed = computed(() => cycle.value?.state === "CLOSED");
const isOpen = computed(() => !props.project.archivedAt && !isClosed.value);
const mayManage = computed(
  () => !props.project.archivedAt && props.project.permissions.includes("cycle.manage"),
);
const canManage = computed(() => mayManage.value && !isClosed.value);
/** What the user can do about the end of the cycle. The unfinished work can move only once. */
const closureTask = computed<CycleClosureTask | undefined>(() => {
  if (!mayManage.value || !cycle.value) return undefined;
  if (cycle.value.state === "ACTIVE") return "close";
  return isClosed.value && !cycle.value.transferredTo ? "transfer" : undefined;
});

const details = computed<{ name: string; value: string; to?: string }[]>(() => {
  if (!cycle.value) return [];
  const { startDate, endDate, owner, startedAt, closedAt, transferredTo } = cycle.value;
  const { dates, fields, period, nobody, startedAt: startedName } = messages.value;
  const days = period(formatCalendarDate(startDate), formatCalendarDate(endDate));
  return [
    { name: dates, value: days },
    { name: fields.owner, value: owner?.name ?? nobody },
    ...(startedAt ? [{ name: startedName, value: formatDateTime(startedAt) }] : []),
    ...(closedAt ? [{ name: messages.value.closedAt, value: formatDateTime(closedAt) }] : []),
    ...(transferredTo
      ? [
          {
            name: messages.value.transferredTo,
            value: transferredTo.name,
            to: toCyclePath(props.workspace.slug, props.project, transferredTo.id),
          },
        ]
      : []),
  ];
});

const heading = useTemplateRef("heading");
/** What the user did last with the cycle, to be read out. */
const notice = ref("");

async function handleStart(): Promise<void> {
  notice.value = "";
  let started: Cycle;
  try {
    started = await start();
  } catch (error) {
    // Somebody was faster. The page then shows what the cycle is now.
    if (isRefusal(error, "CYCLE_NOT_PLANNED")) {
      notice.value = describeCycleRefusal(error);
      await reloadAll();
      return;
    }
    throw error;
  }
  await show(started);
  notice.value = messages.value.start.started(started.name);
  void reloadReport();
  await nextTick();
  heading.value?.focus();
}

const results = useTemplateRef("results");
/** Whether this tab closes the cycle, and not another one. */
let isClosingHere = false;

async function sendClosure(destinationId: string | undefined): Promise<CycleClosure> {
  const isTransfer = destinationId !== undefined && closureTask.value === "transfer";
  isClosureSent = true;
  try {
    return await (isTransfer ? transfer(destinationId) : close(destinationId));
  } catch (refusal) {
    isClosureSent = false;
    throw refusal;
  }
}

function describeClosure({ cycle: closed, transfer: moved }: CycleClosure): string {
  const { outcome } = closureTexts.value;
  const parts = isClosed.value ? [] : [outcome.closed(closed.name)];
  if (moved) {
    const { transferredCount, hiddenCount, skippedCount } = moved;
    const destination = closed.transferredTo?.name ?? outcome.otherCycle;
    parts.push(outcome.transferred(transferredCount, destination));
    if (hiddenCount > 0) parts.push(outcome.hidden(hiddenCount));
    if (skippedCount > 0) parts.push(outcome.skipped(skippedCount));
  } else if (countUnfinishedItems(closed.progress) > 0) {
    parts.push(outcome.notTransferred);
  }
  return parts.join(" ");
}

async function handleClosure(closure: CycleClosure): Promise<void> {
  const outcome = describeClosure(closure);
  isClosingHere = true;
  await show(closure.cycle);
  await nextTick();
  isClosingHere = false;
  isClosureSent = false;
  notice.value = outcome;
  heading.value?.focus();
  await Promise.all([reloadReport(), results.value?.checkAgain()]);
}

/** Somebody was faster. The page then shows what the cycle is now. */
async function handleOvertaken(refusal: unknown): Promise<void> {
  await Promise.all([reloadAll(), results.value?.checkAgain()]);
  await nextTick();
  notice.value = describeCycleRefusal(refusal);
  heading.value?.focus();
}

const plannedItems = useTemplateRef("plannedItems");
/** The work items that the user had chosen to add when the cycle was closed, by name. */
const lostChoice = ref("");

watch(
  () => cycle.value?.state,
  async (state, previous) => {
    if (state !== "CLOSED" || previous === undefined) return;
    lostChoice.value = plannedItems.value?.readChosenNames() ?? "";
    if (isClosingHere) return;
    notice.value = messages.value.page.closedMeanwhile(cycle.value?.name ?? "");
    await nextTick();
    // What had the focus can be gone, such as the dialog that asks about the closure.
    if (document.activeElement === document.body) heading.value?.focus();
  },
);

async function handleRemoval(): Promise<void> {
  try {
    await remove();
  } catch (error) {
    if (isRefusal(error, "CYCLE_NOT_PLANNED")) await reload();
    // Somebody deleted it in the meantime, which is what the user wanted.
    if (!isRefusal(error, "NOT_FOUND")) throw error;
  }
  await navigateTo(listPath.value);
}

const {
  data: members,
  error: membersError,
  refresh: refreshMembers,
} = useWorkspaceMembers(props.workspace.id);
const editTrigger = useTemplateRef("editTrigger");
const editPanel = useTemplateRef("editPanel");
const {
  isOpen: isEditing,
  open: openEdit,
  close: closeEdit,
} = useEditPanel(editPanel, editTrigger, () => Boolean(members.value));

watch(
  isEditing,
  () => {
    // Without the trigger of the form, nothing else takes the focus.
    const isFocusLost = document.activeElement === document.body;
    if (!isEditing.value && isClosed.value && isFocusLost) heading.value?.focus();
  },
  { flush: "post" },
);

async function handleEdit(): Promise<void> {
  notice.value = "";
  await openEdit();
}
</script>

<template>
  <div v-if="cycle" class="space-y-10">
    <div class="space-y-4">
      <div class="space-y-2">
        <CycleStateMark :state="cycle.state" />
        <h1
          ref="heading"
          tabindex="-1"
          class="text-3xl font-semibold tracking-tight wrap-anywhere outline-none"
        >
          {{ cycle.name }}
        </h1>
        <p
          v-if="cycle.description"
          class="max-w-3xl wrap-anywhere whitespace-pre-line text-muted-foreground"
        >
          {{ cycle.description }}
        </p>
        <p v-if="cycle.isLimited" class="max-w-3xl text-sm text-muted-foreground">
          {{ messages.limited }}
        </p>
      </div>
      <ProjectAccessNotice :workspace-id="workspace.id" :project="project" />
      <p role="status" :class="notice ? 'text-sm wrap-anywhere' : 'sr-only'">{{ notice }}</p>
      <div v-if="mayManage && !isEditing" class="flex flex-wrap items-start gap-2 empty:hidden">
        <CycleStart v-if="cycle.state === 'PLANNED'" :name="cycle.name" :start="handleStart" />
        <CycleClosure
          v-if="closureTask"
          :key="closureTask"
          :task="closureTask"
          :cycle="cycle"
          :workspace-id="workspace.id"
          :project-id="project.id"
          :list-path="listPath"
          :send="sendClosure"
          @done="handleClosure"
          @overtaken="handleOvertaken"
        />
        <button
          v-if="canManage"
          ref="editTrigger"
          type="button"
          :class="buttonVariants({ variant: 'outline', size: 'sm', class: 'touch-target' })"
          @click="handleEdit"
        >
          {{ messages.page.edit }}
        </button>
        <RowAction
          v-if="cycle.state === 'PLANNED'"
          :label="messages.remove.submit"
          :subject="cycle.name"
          :question="messages.remove.question(cycle.name)"
          :run="handleRemoval"
          :explain="describeCycleRefusal"
        />
      </div>
      <!-- It stays when somebody else closes the cycle, so that nobody loses what they typed. -->
      <div
        v-if="mayManage && isEditing"
        ref="editPanel"
        role="group"
        tabindex="-1"
        :aria-label="messages.page.edit"
        class="max-w-xl rounded-md border p-4 outline-none"
      >
        <LoadFailure v-if="membersError" :error="membersError.cause" @retry="refreshMembers" />
        <p v-else-if="!members" role="status" class="text-sm text-muted-foreground">
          {{ messages.loadingPeople }}
        </p>
        <CycleForm
          v-else
          :cycle="cycle"
          :members="members"
          :change="change"
          :load="load"
          :show="show"
          @saved="notice = messages.page.saved"
          @close="closeEdit"
        />
      </div>
    </div>

    <section :aria-labelledby="detailsId" class="space-y-4">
      <h2 :id="detailsId" class="text-xl font-semibold">{{ messages.page.details }}</h2>
      <dl class="grid max-w-xl gap-x-6 gap-y-3 text-sm sm:grid-cols-[auto_1fr]">
        <template v-for="{ name, value, to } in details" :key="name">
          <dt class="text-muted-foreground max-sm:-mb-2">{{ name }}</dt>
          <dd class="wrap-anywhere">
            <NuxtLink
              v-if="to"
              :to="to"
              class="inline-flex touch-target items-center rounded-sm font-medium underline underline-offset-4"
            >
              {{ value }}
            </NuxtLink>
            <template v-else>{{ value }}</template>
          </dd>
        </template>
      </dl>
    </section>

    <section :aria-labelledby="progressId" class="space-y-4">
      <div class="space-y-1">
        <h2 :id="progressId" class="text-xl font-semibold">{{ messages.page.progress }}</h2>
        <p class="max-w-3xl text-sm text-muted-foreground">
          {{ isClosed ? messages.page.recordedDetail : messages.page.progressDetail }}
        </p>
      </div>
      <ItemProgressSummary :progress="cycle.progress" />
    </section>

    <LoadFailure v-if="reportFailure" :error="reportFailure" @retry="reloadReport" />
    <p v-else-if="!report" role="status" class="text-sm text-muted-foreground">
      {{ reportTexts.loading }}
    </p>
    <template v-else>
      <CycleWorkload
        :workload="report.workload"
        :scale-name="report.scaleName"
        :has-items="cycle.progress.total > 0"
        :is-recorded="isClosed"
      />
      <CycleScopeChanges
        v-if="report.scope"
        :scope="report.scope"
        :unit="cycle.progress.estimates?.unit"
        :workspace-slug="workspace.slug"
        :is-recorded="isClosed"
      />
    </template>

    <LostInput
      v-if="lostChoice"
      :detail="itemTexts.add.permissionLost"
      :input="lostChoice"
      :discard-label="itemTexts.add.discard"
      @discard="lostChoice = ''"
    />
    <CycleResults
      v-if="isClosed"
      ref="results"
      :workspace-slug="workspace.slug"
      :name="`workspace:${workspace.id}:cycle:${cycle.id}:results`"
      :load="loadResults"
    />
    <PlannedItems
      v-else
      ref="plannedItems"
      :workspace="workspace"
      :project-id="project.id"
      :plan-id="cycle.id"
      :plan-name="cycle.name"
      :empty="messages.page.noItems"
      field-key="cycles"
      :is-open="isOpen"
      :is-secondary="mayManage"
      :add="(itemIds) => membership.add(cycleId, itemIds)"
      :remove="(itemId) => membership.remove(cycleId, itemId)"
      :explain="describeCycleRefusal"
      @changed="reloadAll"
    >
      <template #refusal="{ error }">
        <ConflictingWorkItems :error="error" />
      </template>
    </PlannedItems>
    <LeaveConfirmation
      :is-edited="hasUnsavedEdits || lostChoice !== ''"
      :detail="common.leave.unsaved"
    />
  </div>

  <div v-else-if="isUnavailable" class="space-y-4">
    <h1 class="text-3xl font-semibold tracking-tight">{{ messages.page.unavailable.title }}</h1>
    <p class="text-lg text-muted-foreground">{{ messages.page.unavailable.detail }}</p>
    <NuxtLink :to="listPath" :class="buttonVariants({ size: 'lg', class: 'mt-2 touch-target' })">
      {{ messages.page.unavailable.back }}
    </NuxtLink>
  </div>

  <LoadFailure v-else-if="failure" :error="failure" @retry="reload" />
  <p v-else role="status" class="text-muted-foreground">{{ messages.page.loading }}</p>
</template>
