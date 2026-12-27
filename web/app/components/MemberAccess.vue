<script setup lang="ts">
import type { components } from "~/generated/api";
import { workspaceAccessMessages } from "~/messages/workspaceAccess";

/**
 * Explains what the member may do with the resource. It asks again together with the permissions of the
 * signed-in user and with the tree, so also when they return to the tab. Another member or resource needs another `key`.
 */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  userId: string;
  title: string;
  resource: AccessResource;
}>();

const { $api } = useNuxtApp();
const messages = useMessages(workspaceAccessMessages);
const titleId = useId();
const { permissions } = useWorkspacePermissions(() => props.workspace);
const { tree } = useWorkspaceTree();
const {
  data: catalog,
  error: catalogError,
  refresh: refreshCatalog,
} = useWorkspaceCatalog(props.workspace.id);

const { workspace, userId, resource } = props;
const {
  data: access,
  error: accessError,
  refresh: refreshAccess,
} = useAsyncData(
  `workspace:${workspace.id}:access:${userId}:${resource.kind}:${resource.id}`,
  (): Promise<EffectiveAccess> => {
    const params = {
      path: { workspaceId: workspace.id, userId },
      query: { resourceKind: resource.kind, resourceId: resource.id },
    };
    const request = $api.GET(
      "/api/v1/workspaces/{workspaceId}/members/{userId}/effective-permissions",
      { params },
    );
    return keepWithoutVerdict(unwrap(request), () => access.value);
  },
  { watch: [permissions] },
);
// A refusal loads the tree again, so asking again after one would never end.
watch(tree, () => {
  if (!accessError.value) void refreshAccess();
});
const failure = computed(() => accessError.value?.cause ?? catalogError.value?.cause);

async function retry(): Promise<void> {
  await Promise.all([refreshAccess(), refreshCatalog()]);
}
</script>

<template>
  <section :aria-labelledby="titleId" class="max-w-3xl space-y-4">
    <h2 :id="titleId" class="text-xl font-semibold wrap-anywhere">{{ title }}</h2>
    <LoadFailure v-if="failure" :error="failure" @retry="retry" />
    <EffectiveAccessSummary v-else-if="access && catalog" :access="access" :catalog="catalog" />
    <p v-else role="status" class="text-muted-foreground">{{ messages.loading }}</p>
  </section>
</template>
