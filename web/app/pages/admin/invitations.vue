<script setup lang="ts">
import type { components } from "~/generated/api";
import { invitationMessages } from "~/messages/invitations";

definePageMeta({ layout: "administrator", dashboard: "administrator" });

const messages = useMessages(invitationMessages);
useHead({ title: () => messages.value.title });

const { $api } = useNuxtApp();
const list = useTemplateRef("list");

/** Holds the only copy of the token, until the Administrator leaves the page. */
const issued = shallowRef<components["schemas"]["v1IssueInvitationResponse"]>();

function load(page: number) {
  return unwrap($api.GET("/api/v1/invitations", { params: { query: { page } } }));
}

async function handleIssued(
  response: components["schemas"]["v1IssueInvitationResponse"],
): Promise<void> {
  issued.value = response;
  await list.value?.showFirstPage();
}

async function revoke(id: string): Promise<void> {
  await unwrap($api.DELETE("/api/v1/invitations/{id}", { params: { path: { id } } }));
}

function handleClosed(invitationId: string): void {
  if (issued.value?.invitation.id === invitationId) issued.value = undefined;
}
</script>

<template>
  <div class="space-y-10">
    <PageHeading :title="messages.title" :detail="messages.detail" />

    <InvitationForm @issued="handleIssued" />
    <InvitationLink
      v-if="issued"
      :key="issued.invitation.id"
      :email="issued.invitation.email"
      :token="issued.token"
    />

    <section class="space-y-4">
      <div class="space-y-1">
        <h2 class="text-xl font-semibold">{{ messages.list.title }}</h2>
        <p class="text-sm text-muted-foreground">{{ messages.list.detail }}</p>
      </div>

      <PagedList
        ref="list"
        v-slot="{ item: invitation, reload }"
        name="invitations"
        :load="load"
        :empty="messages.list.empty"
      >
        <InvitationItem
          :invitation="invitation"
          :question="messages.revoke.question(invitation.email)"
          :revoke="() => revoke(invitation.id)"
          :reload="reload"
          @closed="handleClosed(invitation.id)"
        />
      </PagedList>
    </section>
  </div>
</template>
