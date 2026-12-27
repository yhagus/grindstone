<script setup lang="ts">
import type { components } from "~/generated/api";
import { workspaceMemberMessages } from "~/messages/workspaceMembers";

type Workspace = components["schemas"]["v1WorkspaceView"];

const props = defineProps<{ workspace: Workspace }>();

const messages = useMessages(workspaceMemberMessages);
useHead({ title: () => messages.value.title });

const { reload, replaceWorkspace } = useWorkspaceAddress();
const { data: profile, error, refresh } = useProfile();
const isOwner = computed(() => profile.value?.id === props.workspace.ownerId);

/** Whether the API refused something that only the owner may do. */
const wasRefused = ref(false);
const refusal = useTemplateRef("refusal");

// The ownership can change in another tab while this page still offers the controls of the owner.
useOwnershipCheck(props.workspace.id, async () => {
  await reload();
  wasRefused.value = true;
  // The control that had the focus is gone.
  await nextTick();
  refusal.value?.focus();
});

function handleTransferred(workspace: Workspace): void {
  wasRefused.value = false;
  replaceWorkspace(workspace);
}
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
      <p
        v-if="wasRefused && profile && !isOwner"
        ref="refusal"
        role="alert"
        tabindex="-1"
        class="text-sm text-destructive outline-none"
      >
        {{ messages.ownershipLost }}
      </p>
    </div>

    <WorkspaceMembers
      :workspace="workspace"
      :can-manage="isOwner"
      @transferred="handleTransferred"
    />

    <LoadFailure v-if="error" :error="error.cause" @retry="refresh()" />
    <template v-else-if="profile">
      <WorkspaceInvitations v-if="isOwner" :workspace-id="workspace.id" />
      <LeaveWorkspace :workspace="workspace" :is-owner="isOwner" />
    </template>
  </div>
</template>
