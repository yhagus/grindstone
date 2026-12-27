<script setup lang="ts">
import type { components } from "~/generated/api";
import { workspaceMemberMessages } from "~/messages/workspaceMembers";

/** Invites people into the workspace and lists who was invited, for those with `membership.invite`. */
const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const { $api } = useNuxtApp();
const messages = useMessages(workspaceMemberMessages);
const titleId = useId();
const list = useTemplateRef("list");

function load(page: number) {
  const params = { path: { workspaceId: props.workspace.id }, query: { page } };
  return unwrap($api.GET("/api/v1/workspaces/{workspaceId}/invitations", { params }));
}

async function revoke(invitationId: string): Promise<void> {
  const params = { path: { workspaceId: props.workspace.id, invitationId } };
  await unwrap(
    $api.DELETE("/api/v1/workspaces/{workspaceId}/invitations/{invitationId}", { params }),
  );
}
</script>

<template>
  <WorkspaceInvitationForm :workspace="workspace" @issued="list?.showFirstPage()" />

  <section :aria-labelledby="titleId" class="space-y-4">
    <h2 :id="titleId" class="text-xl font-semibold">{{ messages.invitations.title }}</h2>
    <PagedList
      ref="list"
      v-slot="{ item: invitation, reload }"
      :name="`workspace:${workspace.id}:invitations`"
      :load="load"
      :empty="messages.invitations.empty"
    >
      <InvitationItem
        :invitation="invitation"
        :question="messages.invitations.revokeQuestion(invitation.email)"
        :revoke="() => revoke(invitation.id)"
        :reload="reload"
      >
        <!-- A deleted role disappears from a closed invitation, which may have conferred it. -->
        <p
          v-if="invitation.status === 'open' && invitation.assignments.length === 0"
          class="text-sm"
        >
          {{ messages.invitations.noRoles }}
        </p>
        <p
          v-for="{ scope, roles } in invitation.assignments"
          :key="scope.id"
          class="text-sm wrap-anywhere"
        >
          {{ messages.invitations.rolesIn[scope.kind](roles.map(({ name }) => name).join(", ")) }}
        </p>
      </InvitationItem>
    </PagedList>
  </section>
</template>
