<script setup lang="ts">
import { workspaceMemberMessages } from "~/messages/workspaceMembers";

/** Invites people into the workspace and lists who was invited. The API permits it to the owner only. */
const props = defineProps<{ workspaceId: string }>();

const { $api } = useNuxtApp();
const messages = useMessages(workspaceMemberMessages);
const titleId = useId();
const list = useTemplateRef("list");

function load(page: number) {
  const params = { path: { workspaceId: props.workspaceId }, query: { page } };
  return unwrap($api.GET("/api/v1/workspaces/{workspaceId}/invitations", { params }));
}

async function revoke(invitationId: string): Promise<void> {
  const params = { path: { workspaceId: props.workspaceId, invitationId } };
  await unwrap(
    $api.DELETE("/api/v1/workspaces/{workspaceId}/invitations/{invitationId}", { params }),
  );
}
</script>

<template>
  <WorkspaceInvitationForm :workspace-id="workspaceId" @issued="list?.showFirstPage()" />

  <section :aria-labelledby="titleId" class="space-y-4">
    <h2 :id="titleId" class="text-xl font-semibold">{{ messages.invitations.title }}</h2>
    <PagedList
      ref="list"
      v-slot="{ item: invitation, reload }"
      :name="`workspace:${workspaceId}:invitations`"
      :load="load"
      :empty="messages.invitations.empty"
    >
      <InvitationItem
        :invitation="invitation"
        :question="messages.invitations.revokeQuestion(invitation.email)"
        :revoke="() => revoke(invitation.id)"
        :reload="reload"
      />
    </PagedList>
  </section>
</template>
