<script setup lang="ts">
import { buttonVariants } from "~/components/ui/button";
import type { components } from "~/generated/api";
import { workItemMessages } from "~/messages/workItems";

/**
 * Shows the open work item and lets the user edit it, on a page as in a panel. Whoever holds it calls
 * `useOpenWorkItem()`, and asks with `<LeaveConfirmation>` before unsaved edits are left.
 */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  openItem: OpenWorkItem;
}>();

const messages = useMessages(workItemMessages);
const toItemLink = useWorkItemLink(props.workspace.slug);
const { tree } = useWorkspaceTree();
const { canReadIn } = useAutomationAccess();
const { item, isUnavailable, failure, progress, reload } = props.openItem;

const archivedProject = computed(() => {
  const project = item.value && tree.value?.find(item.value.projectId);
  return project && tree.value ? findArchivedProject(tree.value, project) : undefined;
});

const moveOutcome = shallowRef<MoveOutcome>();
// It stays when the user may no longer view the work item after the move.
watch(
  () => item.value?.id,
  (id) => {
    if (id && id !== moveOutcome.value?.single?.id) moveOutcome.value = undefined;
  },
);

const rights = useWorkItemRights(props.workspace.id, Object.values(TASK_PERMISSIONS), () =>
  item.value ? [item.value] : [],
);
/** Everything that the user entered about the work item and did not save, also what is about no field. */
const hasUnsavedInput = collectUnsavedEdits();
reportUnsavedEdits(hasUnsavedInput);

const article = useTemplateRef("article");
const taskOutcome = shallowRef<TaskOutcome>();
/** The work item that the user moved to the Trash, as long as nothing else took its place. */
const trashed = computed(() => {
  const { task, done } = taskOutcome.value ?? {};
  return task === "trash" && isUnavailable.value ? done?.[0] : undefined;
});
/** What the notice says. Somebody can restore or archive the work item again, which makes that wrong. */
const shownTaskOutcome = computed(() => {
  const outcome = taskOutcome.value;
  if (!outcome || trashed.value) return undefined;
  const shown = item.value;
  const [changed] = outcome.done;
  if (!shown || !changed) return outcome;
  const isUndone = isTaskOpen(outcome.task, shown) && isLaterState(shown, changed);
  return shown.id === changed.id && !isUndone ? outcome : undefined;
});
// Another work item takes its place.
watch(
  () => item.value?.id,
  (id) => {
    if (id && id !== taskOutcome.value?.done[0]?.id) taskOutcome.value = undefined;
  },
);
watch(isUnavailable, (isStillUnavailable) => {
  if (!isStillUnavailable) taskOutcome.value = undefined;
});
</script>

<template>
  <div class="space-y-4">
    <WorkItemMoveNotice :outcome="moveOutcome" />
    <WorkItemTaskNotice
      :workspace-id="workspace.id"
      :workspace-slug="workspace.slug"
      :outcome="shownTaskOutcome"
    />
    <!-- Another work item starts afresh, so that no edit of this one moves to it. -->
    <article
      v-if="item"
      ref="article"
      :key="item.id"
      tabindex="-1"
      class="@container space-y-8 outline-none"
    >
      <ArchivedNotice
        v-if="archivedProject?.archivedAt"
        :project-id="archivedProject.id"
        :archived-at="archivedProject.archivedAt"
      />
      <WorkItemArchivedNotice v-if="item.archivedAt" :archived-at="item.archivedAt" />
      <header class="space-y-2">
        <WorkItemParent :workspace="workspace" :open-item="openItem" :item="item" />
        <p v-if="item.sourceComment" class="text-sm wrap-anywhere text-muted-foreground">
          {{ messages.details.fromComment }}
          <NuxtLink
            :to="toItemLink(item.sourceComment.itemKey, item.sourceComment.id)"
            class="inline-flex touch-target items-center rounded-sm font-medium underline underline-offset-4"
          >
            {{ item.sourceComment.itemKey }}: {{ item.sourceComment.itemTitle }}
          </NuxtLink>
        </p>
        <div class="flex flex-wrap items-baseline justify-between gap-x-4 text-sm">
          <NuxtLink
            :to="toWorkItemPath(workspace.slug, item.key)"
            class="inline-flex touch-target items-center rounded-sm font-medium text-muted-foreground underline underline-offset-4"
          >
            {{ item.key }}
          </NuxtLink>
          <p role="status" class="text-muted-foreground">
            {{ messages.details.progress[progress] }}
          </p>
        </div>
        <h1 v-if="openItem.canEdit('title')" class="sr-only">{{ item.key }}: {{ item.title }}</h1>
        <WorkItemTextProperty field="title" :open-item="openItem">
          <template #reading>
            <h1 class="text-3xl font-semibold tracking-tight wrap-anywhere">{{ item.title }}</h1>
          </template>
        </WorkItemTextProperty>
        <!-- What the user can do with the whole work item goes here, as a row of buttons. -->
        <div class="flex flex-wrap items-start gap-2 empty:hidden">
          <WorkItemFollowing :workspace-id="workspace.id" :open-item="openItem" :item="item" />
          <WorkItemReminder :item="item" />
          <WorkItemMoveAction
            :workspace-id="workspace.id"
            :open-item="openItem"
            :item="item"
            :finish="(outcome) => (moveOutcome = outcome)"
          />
          <WorkItemTaskAction
            v-for="task in WORK_ITEM_TASKS"
            :key="task"
            :task="task"
            :workspace-id="workspace.id"
            :open-item="openItem"
            :item="item"
            :rights="rights"
            :has-unsaved-input="hasUnsavedInput"
            :finish="(outcome) => (taskOutcome = outcome)"
            @focus-lost="article?.focus()"
          />
        </div>
      </header>
      <div
        class="grid items-start gap-8 @3xl:grid-cols-[minmax(0,1fr)_20rem] @3xl:grid-rows-[auto_1fr]"
      >
        <WorkItemSection
          v-if="item.description !== undefined"
          :workspace-id="workspace.id"
          name="description"
          :title="messages.fields.description"
        >
          <WorkItemDescription :workspace-id="workspace.id" :open-item="openItem" :item="item" />
        </WorkItemSection>
        <WorkItemProperties
          :workspace="workspace"
          :open-item="openItem"
          :item="item"
          class="@3xl:col-start-2 @3xl:row-span-2 @3xl:row-start-1"
        />
        <div class="space-y-8 @3xl:col-start-1">
          <!-- Each further section goes here, as a `<WorkItemSection>` with a name of its own. -->
          <WorkItemSubItems :workspace="workspace" :open-item="openItem" :item="item" />
          <WorkItemRelationships :workspace="workspace" :open-item="openItem" :item="item" />
          <WorkItemAttachments :workspace-id="workspace.id" :open-item="openItem" :item="item" />
          <WorkItemApprovals :workspace="workspace" :open-item="openItem" :item="item" />
          <WorkItemDiscussion :workspace="workspace" :open-item="openItem" :item="item" />
          <WorkItemAutomationRuns
            v-if="canReadIn(item.listId)"
            :workspace="workspace"
            :item="item"
          />
          <WorkItemHistory :workspace="workspace" :item="item" />
        </div>
      </div>
    </article>

    <WorkItemTrashed v-else-if="trashed" :workspace="workspace" :item="trashed" />

    <!-- It can take the place of what somebody is reading. -->
    <div v-else-if="isUnavailable" role="alert" class="space-y-4">
      <h1 class="text-3xl font-semibold tracking-tight">
        {{ messages.details.unavailable.title }}
      </h1>
      <p class="text-lg text-muted-foreground">{{ messages.details.unavailable.detail }}</p>
      <NuxtLink
        :to="`/${workspace.slug}/work-items`"
        :class="buttonVariants({ size: 'lg', class: 'mt-2 touch-target' })"
      >
        {{ messages.details.unavailable.back }}
      </NuxtLink>
    </div>

    <LoadFailure v-else-if="failure" :error="failure" @retry="reload" />
    <p v-else role="status" class="text-muted-foreground">{{ messages.details.loading }}</p>
  </div>
</template>
