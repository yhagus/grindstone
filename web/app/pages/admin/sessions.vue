<script setup lang="ts">
import type { components } from "~/generated/api";
import { accessManagementMessages } from "~/messages/accessManagement";
import { dashboardMessages } from "~/messages/dashboards";

type UserSession = components["schemas"]["v1UserSessionView"];

definePageMeta({ layout: "administrator", dashboard: "administrator" });

const { $api, $session } = useNuxtApp();
const { locale } = useLocale();
const messages = useMessages(accessManagementMessages);
const dashboards = useMessages(dashboardMessages);
useHead({ title: () => messages.value.sessions.title });

/** Whose session was revoked last. */
const revokedEmail = ref<string>();
const notice = useTemplateRef("notice");

function load(page: number) {
  return unwrap($api.GET("/api/v1/sessions", { params: { query: { page } } }));
}

function describe(session: UserSession): { term: string; description: string }[] {
  const text = messages.value.sessions;
  const { provider, activeIdentity, userAgent, ip, lastUsedAt } = session;
  return [
    { term: text.provider, description: provider === "local" ? text.password : provider },
    {
      term: text.activeIdentity,
      description: activeIdentity ? dashboards.value[activeIdentity].name : text.notChosen,
    },
    { term: text.device, description: userAgent || text.unknown },
    { term: text.address, description: ip || text.unknown },
    {
      term: text.lastUsed,
      description: new Date(lastUsedAt).toLocaleString(locale.value, {
        dateStyle: "medium",
        timeStyle: "short",
      }),
    },
  ];
}

async function revoke({ id, user, current }: UserSession, reload: () => Promise<void>) {
  revokedEmail.value = undefined;
  // Signing out also removes the refresh cookie and tells the other tabs. The route guard then
  // leaves the page.
  if (current) return $session.signOut();

  try {
    const path = { id: user.id, sessionId: id };
    await unwrap($api.DELETE("/api/v1/users/{id}/sessions/{sessionId}", { params: { path } }));
  } catch (error) {
    // It ended in the meantime, which is what the Administrator wanted.
    if (!isRefusal(error, "NOT_FOUND")) throw error;
  }
  await reload();
  revokedEmail.value = user.email;
  // The row had the focus and is gone.
  await nextTick();
  notice.value?.focus();
}
</script>

<template>
  <div class="space-y-8">
    <div class="space-y-2">
      <h1 class="text-3xl font-semibold tracking-tight">{{ messages.sessions.title }}</h1>
      <p class="text-muted-foreground">{{ messages.sessions.detail }}</p>
    </div>
    <p v-if="revokedEmail" ref="notice" role="status" tabindex="-1" class="text-sm outline-none">
      {{ messages.sessions.revoked(revokedEmail) }}
    </p>
    <PagedList
      v-slot="{ item: session, reload }"
      name="sessions"
      :load="load"
      :empty="messages.sessions.empty"
    >
      <div class="flex flex-wrap items-start justify-between gap-x-4 gap-y-1">
        <UserCell :user="session.user" />
        <p v-if="session.current" class="rounded-md bg-secondary px-2 py-1 text-xs font-medium">
          {{ messages.sessions.current }}
        </p>
      </div>
      <dl class="grid gap-x-6 gap-y-1 text-sm sm:grid-cols-[10rem_1fr]">
        <template v-for="{ term, description } in describe(session)" :key="term">
          <dt class="text-muted-foreground">{{ term }}</dt>
          <dd class="mb-1 wrap-anywhere sm:mb-0">{{ description }}</dd>
        </template>
      </dl>
      <RowAction
        :label="messages.sessions.revoke"
        :subject="session.user.email"
        :question="
          session.current
            ? messages.sessions.revokeCurrentQuestion
            : messages.sessions.revokeQuestion(session.user.email)
        "
        :run="() => revoke(session, reload)"
      />
    </PagedList>
  </div>
</template>
