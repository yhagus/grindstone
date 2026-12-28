<script setup lang="ts">
import { buttonVariants } from "~/components/ui/button";
import type { components } from "~/generated/api";
import { commonMessages } from "~/messages/common";
import { cycleMessages } from "~/messages/cycles";

const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  project: PlanningProject;
}>();
definePageMeta({ isOpenToPart: true });

const messages = useMessages(cycleMessages);
const common = useMessages(commonMessages);
const { formatCalendarDate, formatDateTime } = useDates();
const { describeCycleRefusal } = useCycleRefusals();
const hasUnsavedEdits = collectUnsavedEdits();
const detailsId = useId();
const progressId = useId();

const cycleId = String(useRoute().params.cycle);
const { cycle, isUnavailable, failure, reload, show, load, change, start, remove, loadItems } =
  useCycle(props.workspace.id, props.project.id, cycleId);
const membership = useCycleMembership(props.workspace.id, props.project.id);
onScopeDispose(onTabReturn(() => void reload()));
useHead({
  title: () => (isUnavailable.value ? messages.value.page.unavailable.title : cycle.value?.name),
});

const listPath = computed(() => `${toProjectPath(props.workspace.slug, props.project)}/cycles`);
const isOpen = computed(() => !props.project.archivedAt && cycle.value?.state !== "CLOSED");
const canManage = computed(
  () => isOpen.value && props.project.permissions.includes("cycle.manage"),
);

const details = computed(() => {
  if (!cycle.value) return [];
  const { startDate, endDate, owner, startedAt } = cycle.value;
  const { dates, fields, period, nobody, startedAt: startedName } = messages.value;
  const days = period(formatCalendarDate(startDate), formatCalendarDate(endDate));
  return [
    { name: dates, value: days },
    { name: fields.owner, value: owner?.name ?? nobody },
    ...(startedAt ? [{ name: startedName, value: formatDateTime(startedAt) }] : []),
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
      await reload();
      return;
    }
    throw error;
  }
  await show(started);
  notice.value = messages.value.start.started(started.name);
  await nextTick();
  heading.value?.focus();
}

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

const editTrigger = useTemplateRef("editTrigger");
const editPanel = useTemplateRef("editPanel");
const {
  isOpen: isEditing,
  open: openEdit,
  close: closeEdit,
} = useInlinePanel(editPanel, editTrigger, (opened) => opened.querySelector("input")?.focus());

async function handleEdit(): Promise<void> {
  notice.value = "";
  await openEdit();
}

const {
  data: members,
  error: membersError,
  refresh: refreshMembers,
} = useWorkspaceMembers(props.workspace.id);

function isIncluded({ cycles }: WorkItem): boolean {
  return Boolean(cycles?.some(({ id }) => id === cycleId));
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
      <div v-if="canManage && !isEditing" class="flex flex-wrap items-start gap-2">
        <CycleStart v-if="cycle.state === 'PLANNED'" :name="cycle.name" :start="handleStart" />
        <button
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
      <div
        v-if="canManage && isEditing"
        ref="editPanel"
        role="group"
        :aria-label="messages.page.edit"
        class="max-w-xl rounded-md border p-4"
      >
        <LoadFailure v-if="membersError" :error="membersError.cause" @retry="refreshMembers" />
        <CycleForm
          v-else
          :cycle="cycle"
          :members="members ?? []"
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
        <template v-for="{ name, value } in details" :key="name">
          <dt class="text-muted-foreground max-sm:-mb-2">{{ name }}</dt>
          <dd class="wrap-anywhere">{{ value }}</dd>
        </template>
      </dl>
    </section>

    <section :aria-labelledby="progressId" class="space-y-4">
      <div class="space-y-1">
        <h2 :id="progressId" class="text-xl font-semibold">{{ messages.page.progress }}</h2>
        <p class="text-sm text-muted-foreground">{{ messages.page.progressDetail }}</p>
      </div>
      <ItemProgressSummary :progress="cycle.progress" />
    </section>

    <PlannedItems
      :workspace="workspace"
      :project-id="project.id"
      :plan-name="cycle.name"
      :name="`workspace:${workspace.id}:cycle:${cycle.id}:items`"
      :load="loadItems"
      :empty="messages.page.noItems"
      field-key="cycles"
      :is-open="isOpen"
      :is-included="isIncluded"
      :add="(itemIds) => membership.add(cycleId, itemIds)"
      :remove="(itemId) => membership.remove(cycleId, itemId)"
      :explain="describeCycleRefusal"
      @changed="reload"
    >
      <template #refusal="{ error }">
        <ConflictingWorkItems :error="error" />
      </template>
    </PlannedItems>
    <LeaveConfirmation :is-edited="hasUnsavedEdits" :detail="common.leave.unsaved" />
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
