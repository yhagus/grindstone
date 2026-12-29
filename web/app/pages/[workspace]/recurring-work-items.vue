<script setup lang="ts">
import type { RouteLocationNormalizedLoaded } from "vue-router";

import type { components } from "~/generated/api";
import { recurringWorkItemMessages } from "~/messages/recurringWorkItems";
import { treeMessages } from "~/messages/tree";
import { workspaceMessages } from "~/messages/workspaces";

/**
 * The frame of every page in the directory recurring-work-items, for whoever manages schedules in the
 * workspace or in one of its places. Each receives `workspace` and `tree`.
 */
const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const messages = useMessages(recurringWorkItemMessages);
const workspaceTexts = useMessages(workspaceMessages);
const treeTexts = useMessages(treeMessages);
const {
  can,
  isLoaded,
  failure: permissionsFailure,
  reload: reloadPermissions,
} = useWorkspacePermissions(() => props.workspace);
const { tree, failure: treeFailure, reload: reloadTree } = useWorkspaceTree();

useHead({ title: () => messages.value.title });

const failure = computed(() => permissionsFailure.value ?? treeFailure.value);
const canManage = computed(
  () =>
    can(MANAGE_RECURRING_WORK_ITEMS) ||
    (tree.value !== undefined && holdsSomewhere(tree.value, [MANAGE_RECURRING_WORK_ITEMS])),
);

async function retry(): Promise<void> {
  await Promise.all([reloadPermissions(), reloadTree()]);
}

/** Without the address of the workspace, so that a form stays when that changes. */
function toPageKey({ matched, params }: RouteLocationNormalizedLoaded): string {
  return [matched[2]?.path, params.schedule].join(":");
}
</script>

<template>
  <div class="space-y-8">
    <WorkspaceAccessNotice :workspace="workspace" />
    <LoadFailure v-if="failure" :error="failure" @retry="retry" />
    <p v-else-if="!isLoaded" role="status" class="text-muted-foreground">
      {{ workspaceTexts.permissionsLoading }}
    </p>
    <p v-else-if="!tree" role="status" class="text-muted-foreground">{{ treeTexts.loading }}</p>
    <div v-else-if="!canManage" class="space-y-2">
      <h1 class="text-3xl font-semibold tracking-tight">{{ messages.title }}</h1>
      <p>{{ messages.notPermitted }}</p>
    </div>
    <NuxtPage v-else :workspace="workspace" :tree="tree" :page-key="toPageKey" />
  </div>
</template>
