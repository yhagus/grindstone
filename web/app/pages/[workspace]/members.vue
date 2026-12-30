<script setup lang="ts">
import type { components } from "~/generated/api";
import { serviceAccountMessages } from "~/messages/personalTokens";
import { webhookMessages } from "~/messages/webhooks";
import { workspaceMemberMessages } from "~/messages/workspaceMembers";

const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const hooks = useMessages(webhookMessages);
const accounts = useMessages(serviceAccountMessages);
const messages = useMessages(workspaceMemberMessages);
useHead({ title: () => messages.value.title });

const { replaceWorkspace } = useWorkspaceAddress();
const { can, isOwner, isLoaded, failure, reload } = useWorkspacePermissions(() => props.workspace);
</script>

<template>
  <div class="space-y-10">
    <div class="space-y-4">
      <PageHeading :title="messages.title" :detail="messages.detail(workspace.name)" />
      <NuxtLink
        v-if="can('membership.invite')"
        :to="`/${workspace.slug}/service-accounts`"
        class="inline-flex touch-target items-center text-sm font-medium underline underline-offset-4"
        >{{ accounts.title }}</NuxtLink
      >
      <NuxtLink
        v-if="can('workspace.update')"
        :to="`/${workspace.slug}/webhooks`"
        class="ms-3 inline-flex touch-target items-center text-sm font-medium underline underline-offset-4"
        >{{ hooks.title }}</NuxtLink
      >
      <WorkspaceAccessNotice :workspace="workspace" />
    </div>

    <WorkspaceMembers :workspace="workspace" @transferred="replaceWorkspace" />

    <LoadFailure v-if="failure" :error="failure" @retry="reload" />
    <template v-else-if="isLoaded">
      <WorkspaceInvitations v-if="can('membership.invite')" :workspace="workspace" />
      <LeaveWorkspace :workspace="workspace" :is-owner="isOwner" />
    </template>
  </div>
</template>
