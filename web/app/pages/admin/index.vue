<script setup lang="ts">
import { dashboardMessages } from "~/messages/dashboards";

definePageMeta({ layout: "administrator", dashboard: "administrator" });

const messages = useMessages(dashboardMessages);
useHead({ title: () => messages.value.administrator.title });
</script>

<template>
  <div class="space-y-8">
    <div class="flex flex-wrap items-center justify-between gap-4">
      <h1 class="text-3xl font-semibold tracking-tight">{{ messages.administrator.title }}</h1>
      <SignOutButton />
    </div>
    <UserProfile />
  </div>
</template>
