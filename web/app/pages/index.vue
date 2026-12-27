<script setup lang="ts">
import { dashboardMessages } from "~/messages/dashboards";

definePageMeta({ layout: "staff", dashboard: "staff" });

const messages = useMessages(dashboardMessages);
useHead({ title: () => messages.value.staff.title });

// UserProfile loads it and explains a failure, once for the whole page.
const profile = useLoadedProfile();
</script>

<template>
  <div class="space-y-8">
    <div class="flex flex-wrap items-center justify-between gap-4">
      <h1 class="text-3xl font-semibold tracking-tight">{{ messages.staff.title }}</h1>
      <SignOutButton />
    </div>
    <MyWorkspaces v-if="profile" :can-create="profile.permissions.includes('workspaces:create')" />
    <UserProfile />
  </div>
</template>
