<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import type { components } from "~/generated/api";
import { commonMessages } from "~/messages/common";
import { invitationMessages } from "~/messages/invitations";

definePageMeta({ layout: "administrator", dashboard: "administrator" });

const PAGE_SIZE = 20;

const common = useMessages(commonMessages);
const messages = useMessages(invitationMessages);
const { describeApiError } = useApiErrorMessages();
useHead({ title: () => messages.value.title });

const { $api } = useNuxtApp();
const page = ref(1);
const {
  data: invitations,
  error,
  refresh,
} = useAsyncData(
  "invitations",
  () =>
    unwrap(
      $api.GET("/api/v1/invitations", {
        params: { query: { page: page.value, limit: PAGE_SIZE } },
      }),
    ),
  { watch: [page] },
);

/** Holds the only copy of the token, until the Administrator leaves the page. */
const issued = shallowRef<components["schemas"]["v1IssueInvitationResponse"]>();

async function handleIssued(
  response: components["schemas"]["v1IssueInvitationResponse"],
): Promise<void> {
  issued.value = response;
  // The new invitation is on the first page. Going there loads it.
  if (page.value === 1) await refresh();
  else page.value = 1;
}

async function handleClosed(invitationId: string): Promise<void> {
  if (issued.value?.invitation.id === invitationId) issued.value = undefined;
  await refresh();
}
</script>

<template>
  <div class="space-y-10">
    <div class="space-y-2">
      <h1 class="text-3xl font-semibold tracking-tight">{{ messages.title }}</h1>
      <p class="text-muted-foreground">{{ messages.detail }}</p>
    </div>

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

      <template v-if="error">
        <Alert variant="destructive">
          <CircleAlert aria-hidden="true" />
          <AlertDescription>{{ describeApiError(error.cause) }}</AlertDescription>
        </Alert>
        <Button @click="refresh()">{{ common.tryAgain }}</Button>
      </template>
      <p v-else-if="!invitations" role="status" class="text-muted-foreground">
        {{ messages.list.loading }}
      </p>
      <p v-else-if="invitations.total === 0">{{ messages.list.empty }}</p>
      <template v-else>
        <ul class="divide-y border-y">
          <InvitationItem
            v-for="invitation in invitations.items"
            :key="invitation.id"
            :invitation="invitation"
            @closed="handleClosed(invitation.id)"
          />
        </ul>
        <InvitationPages v-model="page" :count="Math.ceil(invitations.total / PAGE_SIZE)" />
      </template>
    </section>
  </div>
</template>
