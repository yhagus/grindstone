<script setup lang="ts">
import type { components } from "~/generated/api";
import { estimationMessages } from "~/messages/estimation";
import { workItemSettingsMessages } from "~/messages/workItemSettings";
import { workspaceMessages } from "~/messages/workspaces";

/**
 * The frame of every page in the directory work-item-settings. Each is about one catalog and receives
 * `workspace` and `canManage`. To add one, give it a line in `screens`.
 */
const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const route = useRoute();
const messages = useMessages(workItemSettingsMessages);
const estimationTexts = useMessages(estimationMessages);
const workspaceTexts = useMessages(workspaceMessages);
const { can, isLoaded, failure, reload } = useWorkspacePermissions(() => props.workspace);

const screens = computed(() => {
  const path = `/${props.workspace.slug}/work-item-settings`;
  return [
    { path, label: messages.value.types.title },
    { path: `${path}/priorities`, label: messages.value.priorities.title },
    { path: `${path}/estimation`, label: estimationTexts.value.title },
    { path: `${path}/relationships`, label: messages.value.relationships.title },
    { path: `${path}/templates`, label: messages.value.templates.title },
  ];
});

useHead({ title: () => messages.value.title });
announceBreadcrumbs(() => screens.value.filter(({ path }) => path === route.path));
</script>

<template>
  <div class="space-y-8">
    <div class="space-y-4">
      <PageHeading :title="messages.title" :detail="messages.detail(workspace.name)" />
      <WorkspaceAccessNotice :workspace="workspace" />
    </div>
    <SectionNavigation :label="messages.navigation" :links="screens" />

    <LoadFailure v-if="failure" :error="failure" @retry="reload" />
    <p v-else-if="!isLoaded" role="status" class="text-muted-foreground">
      {{ workspaceTexts.permissionsLoading }}
    </p>
    <NuxtPage v-else :workspace="workspace" :can-manage="can('work_item.configure')" />
  </div>
</template>
