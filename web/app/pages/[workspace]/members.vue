<script setup lang="ts">
import type { components } from "~/generated/api";
import { workspaceMemberMessages } from "~/messages/workspaceMembers";

const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const messages = useMessages(workspaceMemberMessages);
useHead({ title: () => messages.value.title });

const { replaceWorkspace } = useWorkspaceAddress();
const { data: profile, error, refresh } = useProfile();
const isOwner = computed(() => profile.value?.id === props.workspace.ownerId);
</script>

<template>
  <div class="space-y-10">
    <div class="space-y-4">
      <NuxtLink
        :to="`/${workspace.slug}`"
        class="rounded-sm wrap-anywhere underline underline-offset-4"
      >
        {{ workspace.name }}
      </NuxtLink>
      <PageHeading :title="messages.title" :detail="messages.detail(workspace.name)" />
      <OwnershipNotice :workspace-id="workspace.id" :is-owner="isOwner" />
    </div>

    <WorkspaceMembers
      :workspace="workspace"
      :can-manage="isOwner"
      @transferred="replaceWorkspace"
    />

    <LoadFailure v-if="error" :error="error.cause" @retry="refresh()" />
    <template v-else-if="profile">
      <WorkspaceInvitations v-if="isOwner" :workspace-id="workspace.id" />
      <LeaveWorkspace :workspace="workspace" :is-owner="isOwner" />
    </template>
  </div>
</template>
