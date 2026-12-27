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
</script>

<template>
  <!-- Another work item starts afresh, so that no edit of this one moves to it. -->
  <article v-if="item" :key="item.id" class="space-y-8">
    <ArchivedNotice
      v-if="archivedProject?.archivedAt"
      :project-id="archivedProject.id"
      :archived-at="archivedProject.archivedAt"
    />
    <header class="space-y-2">
      <div class="flex flex-wrap items-baseline justify-between gap-x-4 text-sm">
        <p class="font-medium text-muted-foreground">{{ item.key }}</p>
        <p role="status" class="text-muted-foreground">{{ messages.details.progress[progress] }}</p>
      </div>
      <h1 v-if="openItem.canEdit('title')" class="sr-only">{{ item.key }}: {{ item.title }}</h1>
      <WorkItemTextProperty field="title" :open-item="openItem">
        <template #reading>
          <h1 class="text-3xl font-semibold tracking-tight wrap-anywhere">{{ item.title }}</h1>
        </template>
      </WorkItemTextProperty>
    </header>
    <div class="grid items-start gap-8 lg:grid-cols-[minmax(0,1fr)_20rem]">
      <WorkItemTextProperty
        v-if="item.description !== undefined"
        field="description"
        :open-item="openItem"
      />
      <WorkItemProperties
        :workspace="workspace"
        :open-item="openItem"
        :item="item"
        class="lg:col-start-2 lg:row-span-2 lg:row-start-1"
      />
      <WorkItemHistory :workspace-id="workspace.id" :item="item" />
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
</template>
