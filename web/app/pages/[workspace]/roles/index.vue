<script setup lang="ts">
import type { components } from "~/generated/api";
import { workspaceRoleMessages } from "~/messages/workspaceRoles";
import { workspaceMessages } from "~/messages/workspaces";

const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const { $api } = useNuxtApp();
const messages = useMessages(workspaceRoleMessages);
const workspaces = useMessages(workspaceMessages);
const createTitleId = useId();
useHead({ title: () => messages.value.title });

const { can, isLoaded, failure, reload } = useWorkspacePermissions(() => props.workspace);
const { tree, isLoading: isTreeLoading } = useWorkspaceTree();
const canRead = computed(
  () =>
    ROLE_READING_PERMISSIONS.some(can) ||
    (tree.value !== undefined && canAssignSomewhere(tree.value)),
);
/** The tree can still show that the user assigns roles in a project or folder. */
const isDecided = computed(
  () => isLoaded.value && (canRead.value || tree.value !== undefined || !isTreeLoading.value),
);

/** A new role permits nothing. Its own page then offers the permissions. */
function create(name: string): Promise<WorkspaceRole> {
  const params = { path: { workspaceId: props.workspace.id } };
  return unwrap(
    $api.POST("/api/v1/workspaces/{workspaceId}/roles", { params, body: { name, grants: [] } }),
  );
}
</script>

<template>
  <div class="space-y-10">
    <div class="space-y-4">
      <PageHeading :title="messages.title" :detail="messages.detail(workspace.name)" />
      <WorkspaceAccessNotice :workspace="workspace" />
    </div>

    <LoadFailure v-if="failure" :error="failure" @retry="reload" />
    <p v-else-if="!isDecided" role="status" class="text-muted-foreground">
      {{ workspaces.permissionsLoading }}
    </p>
    <p v-else-if="!canRead">{{ messages.notPermitted }}</p>
    <template v-else>
      <section
        v-if="can('workspace.manage_roles')"
        :aria-labelledby="createTitleId"
        class="space-y-4"
      >
        <h2 :id="createTitleId" class="text-xl font-semibold">{{ messages.create.title }}</h2>
        <RoleNameForm
          :workspace="workspace"
          :label="messages.fields.name"
          :hint="messages.create.hint"
          :submit-label="messages.create.submit"
          :submitting-label="messages.create.submitting"
          :create="create"
        />
      </section>
      <WorkspaceRoles :workspace="workspace" :can-manage="can('workspace.manage_roles')" />
    </template>
  </div>
</template>
