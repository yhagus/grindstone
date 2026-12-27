<script setup lang="ts">
import { invitationMessages } from "~/messages/invitations";
import { workspaceMemberMessages } from "~/messages/workspaceMembers";

/** The open invitations into workspaces that the Staff user can accept. */
const { $api } = useNuxtApp();
const { locale } = useLocale();
const messages = useMessages(workspaceMemberMessages);
const invitations = useMessages(invitationMessages);
const titleId = useId();
const openFromHere = useNavigationFromHere();

function load(page: number) {
  return unwrap($api.GET("/api/v1/workspace-invitations", { params: { query: { page } } }));
}

function describeExpiry(date: string): string {
  const options = { dateStyle: "medium", timeStyle: "short" } as const;
  return invitations.value.list.expiresAt(new Date(date).toLocaleString(locale.value, options));
}

async function accept(invitationId: string): Promise<void> {
  const params = { path: { invitationId } };
  const workspace = await unwrap(
    $api.POST("/api/v1/workspace-invitations/{invitationId}/accept", { params }),
  );
  await openFromHere(`/${workspace.slug}`);
}

function explainRefusal(error: unknown): string | undefined {
  return isRefusal(error, "WORKSPACE_INVITATION_CLOSED")
    ? messages.value.received.closed
    : undefined;
}
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-4">
    <h2 :id="titleId" class="text-xl font-semibold">{{ messages.received.title }}</h2>
    <PagedList
      v-slot="{ item: invitation }"
      name="received-invitations"
      :load="load"
      :empty="messages.received.empty"
      refresh-on-return
    >
      <div class="space-y-1">
        <p class="font-medium wrap-anywhere">{{ invitation.workspace.name }}</p>
        <p class="text-sm text-muted-foreground">{{ describeExpiry(invitation.expiresAt) }}</p>
      </div>
      <RowAction
        :label="messages.received.accept"
        :subject="invitation.workspace.name"
        :run="() => accept(invitation.id)"
        :explain="explainRefusal"
      />
    </PagedList>
  </section>
</template>
