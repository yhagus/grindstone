<script setup lang="ts">
import { buttonVariants } from "~/components/ui/button";
import type { components } from "~/generated/api";
import { workspaceRoleMessages } from "~/messages/workspaceRoles";

const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const { $api } = useNuxtApp();
const route = useRoute();
const messages = useMessages(workspaceRoleMessages);
const roleId = computed(() => String(route.params.role));

const {
  can,
  isLoaded,
  failure: permissionsFailure,
  reload: reloadPermissions,
} = useWorkspacePermissions(() => props.workspace);
const {
  data: catalog,
  error: catalogError,
  refresh: refreshCatalog,
} = useWorkspaceCatalog(props.workspace.id);
const {
  data: loadedRole,
  error: roleError,
  refresh: refreshRole,
} = useAsyncData(
  () => `workspace:${props.workspace.id}:role:${roleId.value}`,
  async (): Promise<WorkspaceRole> => {
    const params = { path: { workspaceId: props.workspace.id, roleId: roleId.value } };
    try {
      return await unwrap($api.GET("/api/v1/workspaces/{workspaceId}/roles/{roleId}", { params }));
    } catch (failure) {
      // An open form stays while the API cannot be reached.
      const known = role.value;
      if (known && !isVerdict(failure)) return known;
      throw failure;
    }
  },
);

// Nuxt keeps the previous role until the one at another address arrives.
const role = computed(() =>
  loadedRole.value?.id === roleId.value.toLowerCase() ? loadedRole.value : undefined,
);
// The API answers BAD_REQUEST for an address that no role can have.
const isMissing = computed(
  () =>
    isRefusal(roleError.value?.cause, "NOT_FOUND") ||
    isRefusal(roleError.value?.cause, "BAD_REQUEST"),
);
const isForbidden = computed(() => isRefusal(roleError.value?.cause, "AUTH_FORBIDDEN"));
const failure = computed(
  () => roleError.value?.cause ?? catalogError.value?.cause ?? permissionsFailure.value,
);

useHead({
  title: () => (isMissing.value ? messages.value.role.missing : (role.value?.name ?? undefined)),
});
onScopeDispose(onTabReturn(() => void refreshRole()));

async function retry(): Promise<void> {
  await Promise.all([refreshRole(), refreshCatalog(), reloadPermissions()]);
}

function handleChange(changed: WorkspaceRole): void {
  loadedRole.value = changed;
  // The user may hold this role.
  void reloadPermissions();
}
</script>

<template>
  <div class="space-y-8">
    <WorkspaceAccessNotice :workspace="workspace" />

    <div v-if="isMissing" class="space-y-4">
      <h1 class="text-3xl font-semibold tracking-tight">{{ messages.role.missing }}</h1>
      <p class="text-muted-foreground">{{ messages.role.missingDetail }}</p>
      <NuxtLink :to="`/${workspace.slug}/roles`" :class="buttonVariants()">
        {{ messages.role.backToList }}
      </NuxtLink>
    </div>
    <p v-else-if="isForbidden">{{ messages.notPermitted }}</p>
    <LoadFailure v-else-if="failure" :error="failure" @retry="retry" />
    <p v-else-if="!role || !catalog || !isLoaded" role="status" class="text-muted-foreground">
      {{ messages.role.loading }}
    </p>

    <template v-else>
      <PageHeading
        :title="role.name"
        :detail="messages.role.detail(workspace.name)"
        class="wrap-anywhere"
      >
        <PresetMark :preset="role.preset" />
        <p v-if="role.preset === 'owner'" class="text-sm">{{ messages.role.ownership }}</p>
      </PageHeading>

      <WorkspaceRoleForm
        v-if="can('workspace.manage_roles')"
        :key="role.id"
        :workspace-id="workspace.id"
        :role="role"
        :catalog="catalog"
        @changed="handleChange"
      />
      <section v-else class="space-y-4">
        <p>{{ messages.role.readOnly }}</p>
        <p v-if="role.description" class="wrap-anywhere">{{ role.description }}</p>
        <h2 class="text-xl font-semibold">{{ messages.role.permissions }}</h2>
        <RoleGrantSummary
          :grants="role.grants"
          :catalog="catalog"
          :empty="messages.role.noPermissions"
        />
      </section>
    </template>
  </div>
</template>
