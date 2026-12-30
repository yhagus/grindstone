<script setup lang="ts">
import type { components } from "~/generated/api";
import { serviceAccountMessages } from "~/messages/personalTokens";

const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();
const messages = useMessages(serviceAccountMessages);
const { can, failure, reload, isLoaded } = useWorkspacePermissions(() => props.workspace);
const { places, assignerPermissions } = useAccessPlaces(() => props.workspace);
const {
  items: roles,
  failure: rolesFailure,
  reload: reloadRoles,
} = useWorkspaceRoles(() => props.workspace, assignerPermissions);
const roleIds = shallowRef<string[]>([]);
const scopes = shallowRef<ScopeRoles[]>([]);
const assignments = computed(() => {
  const selected = scopes.value.map((item) => ({ scopeId: item.scope.id, roleIds: item.roleIds }));
  if (can("membership.assign_roles") && roleIds.value.length)
    selected.unshift({ scopeId: props.workspace.id, roleIds: roleIds.value });
  return selected;
});
function clearRoles() {
  roleIds.value = [];
  scopes.value = [];
}
</script>

<template>
  <LoadFailure v-if="failure" :error="failure" @retry="reload" />
  <CredentialManager
    v-else-if="can('membership.invite')"
    :workspace="workspace"
    :assignments="assignments"
    @issued="clearRoles"
  >
    <LoadFailure v-if="rolesFailure" :error="rolesFailure" @retry="reloadRoles" />
    <template v-else-if="roles">
      <RoleChecklist
        v-if="can('membership.assign_roles')"
        v-model="roleIds"
        :legend="messages.roles"
        :roles="roles"
      />
      <InvitationScopes v-model="scopes" :places="places" :roles="roles" />
    </template>
  </CredentialManager>
  <p v-else-if="isLoaded" role="alert">{{ messages.denied }}</p>
</template>
