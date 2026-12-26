<script setup lang="ts">
import { accessManagementMessages } from "~/messages/accessManagement";
import { dashboardMessages } from "~/messages/dashboards";

definePageMeta({ layout: "administrator", dashboard: "administrator" });

const messages = useMessages(accessManagementMessages);
const dashboards = useMessages(dashboardMessages);
useHead({ title: () => messages.value.users.title });

const { search, load } = useUserSearch();
</script>

<template>
  <div class="space-y-8">
    <div class="space-y-2">
      <h1 class="text-3xl font-semibold tracking-tight">{{ messages.users.title }}</h1>
      <p class="text-muted-foreground">{{ messages.users.detail }}</p>
    </div>
    <UserSearch v-model="search" />
    <PagedList v-slot="{ item: user }" name="users" :load="load" :empty="messages.noUsers">
      <UserCell :user="user" />
      <p class="text-sm">
        {{ user.emailVerified ? messages.users.verified : messages.users.unverified }}
      </p>
      <ul :aria-label="messages.users.identities" class="flex flex-wrap gap-x-6 gap-y-1 text-sm">
        <li v-for="{ identityType, enabled } in user.identities" :key="identityType">
          {{ dashboards[identityType].name }}:
          {{ enabled ? messages.identity.enabled : messages.identity.disabled }}
        </li>
      </ul>
    </PagedList>
  </div>
</template>
