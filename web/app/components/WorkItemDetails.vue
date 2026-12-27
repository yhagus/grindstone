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
const { tree } = useWorkspaceTree();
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
</script>

<template>
  <div class="space-y-4">
    <WorkItemMoveNotice :outcome="moveOutcome" />
    <!-- Another work item starts afresh, so that no edit of this one moves to it. -->
    <article v-if="item" :key="item.id" class="@container space-y-8">
      <ArchivedNotice
        v-if="archivedProject?.archivedAt"
        :project-id="archivedProject.id"
        :archived-at="archivedProject.archivedAt"
      />
      <header class="space-y-2">
        <WorkItemParent :workspace="workspace" :open-item="openItem" :item="item" />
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
          <WorkItemMoveAction
            :workspace-id="workspace.id"
            :open-item="openItem"
            :item="item"
            :finish="(outcome) => (moveOutcome = outcome)"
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
          <WorkItemTextProperty field="description" :open-item="openItem">
            <template #reading>
              <p class="text-sm wrap-anywhere whitespace-pre-line">
                {{ item.description || messages.none }}
              </p>
            </template>
          </WorkItemTextProperty>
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
          <WorkItemHistory :workspace-id="workspace.id" :item="item" />
        </div>
      </div>
    </article>

    <div v-else-if="isUnavailable" class="space-y-4">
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
