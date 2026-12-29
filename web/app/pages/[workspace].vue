<script setup lang="ts">
import type { RouteLocationNormalizedLoaded } from "vue-router";

import { buttonVariants } from "~/components/ui/button";
import { commonMessages } from "~/messages/common";
import { workspaceMessages } from "~/messages/workspaces";

/**
 * Finds the workspace at the address for every page in the directory [workspace], which receives it
 * as the property `workspace`. Other addresses stay unknown pages, because no workspace can be there.
 * The constant key keeps the page, with its forms and focus, when the workspace moves to a new address.
 */
definePageMeta({
  layout: "staff",
  dashboard: "staff",
  path: "/:workspace([a-z0-9-]{2,40})",
  key: "workspace",
});

const router = useRouter();
const common = useMessages(commonMessages);
const messages = useMessages(workspaceMessages);
const { workspace, isUnavailable, failure, reload } = useWorkspaceAddress();
const { reload: reloadPermissions } = useWorkspacePermissions(workspace);
useWorkspaceAccess(workspace, reload, reloadPermissions);
useTreeUpdates();
revealOpenEntry();
announceOpenWorkspace(
  workspace,
  computed(() => isUnavailable.value || Boolean(failure.value)),
  async () => {
    await Promise.all([reload(), reloadPermissions()]);
  },
);

useHead({
  title: () => (isUnavailable.value ? messages.value.unavailable.title : undefined),
});

function toPageKey({ matched, params }: RouteLocationNormalizedLoaded): string {
  const { folder = "", list = "", page = "" } = params;
  return [workspace.value?.id, matched[1]?.path, folder, list, page].join(":");
}

/** Puts the current address in place of a former one. The rest of the link stays. */
async function showCurrentAddress(slug: string): Promise<void> {
  const { name, params, query, hash } = router.currentRoute.value;
  // The user may have left for a page outside any workspace.
  if (!params.workspace || params.workspace === slug) return;
  await router.replace({ name, params: { ...params, workspace: slug }, query, hash });
}

watch(
  () => workspace.value?.slug,
  (slug) => {
    if (slug) void showCurrentAddress(slug);
  },
  { immediate: true },
);
</script>

<template>
  <!-- Another workspace starts its pages afresh, so that nothing of the previous one stays, and so does
       another folder, list or page. A page with pages of its own, which is the second record of the route,
       stays while these change. -->
  <div v-if="workspace">
    <NuxtPage :workspace="workspace" :page-key="toPageKey" />
    <WorkItemCreationDialog :key="workspace.id" :workspace="workspace" />
    <ReminderDialog :key="workspace.id" :workspace="workspace" />
  </div>

  <div v-else-if="isUnavailable" class="space-y-4">
    <h1 class="text-3xl font-semibold tracking-tight">{{ messages.unavailable.title }}</h1>
    <p class="text-lg text-muted-foreground">{{ messages.unavailable.detail }}</p>
    <NuxtLink to="/" :class="buttonVariants({ size: 'lg', class: 'mt-2' })">
      {{ common.goToStart }}
    </NuxtLink>
  </div>

  <LoadFailure v-else-if="failure" :error="failure" @retry="reload" />
  <p v-else role="status" class="text-muted-foreground">{{ messages.loading }}</p>
</template>
