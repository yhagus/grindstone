<script setup lang="ts">
import { dashboardMessages } from "~/messages/dashboards";

definePageMeta({ layout: "administrator", dashboard: "administrator" });

const profile = useLoadedProfile();
const messages = useMessages(dashboardMessages);
useHead({ title: () => messages.value.administrator.title });
</script>

<template>
  <div class="max-w-5xl space-y-7">
    <div class="flex flex-wrap items-center justify-between gap-4">
      <h1 class="text-2xl font-semibold tracking-tight">{{ messages.administrator.title }}</h1>
      <SignOutButton />
    </div>
    <SystemHealth v-if="profile?.permissions.includes('settings:read')" overview />
    <UserProfile />
  </div>
</template>
