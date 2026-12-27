<script setup lang="ts">
import type { components } from "~/generated/api";
import { workspaceMemberMessages } from "~/messages/workspaceMembers";

const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const messages = useMessages(workspaceMemberMessages);
useHead({ title: () => messages.value.title });

const { replaceWorkspace } = useWorkspaceAddress();
const { can, isOwner, isLoaded, failure, reload } = useWorkspacePermissions(() => props.workspace);
</script>

<template>
  <div class="space-y-10">
    <div class="space-y-4">
      <PageHeading :title="messages.title" :detail="messages.detail(workspace.name)" />
      <WorkspaceAccessNotice :workspace="workspace" />
    </div>

    <WorkspaceMembers :workspace="workspace" @transferred="replaceWorkspace" />

    <LoadFailure v-if="failure" :error="failure" @retry="reload" />
    <template v-else-if="isLoaded">
      <WorkspaceInvitations v-if="can('membership.invite')" :workspace-id="workspace.id" />
      <LeaveWorkspace :workspace="workspace" :is-owner="isOwner" />
    </template>
  </div>
</template>
