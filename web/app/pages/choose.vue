<script setup lang="ts">
import { dashboardMessages } from "~/messages/dashboards";

definePageMeta({ dashboard: "not-chosen" });

const messages = useMessages(dashboardMessages);
useHead({ title: () => messages.value.choose.title });
</script>

<template>
  <div class="mx-auto max-w-sm space-y-6">
    <h1 class="text-3xl font-semibold tracking-tight">{{ messages.choose.title }}</h1>
    <p>{{ messages.choose.detail }}</p>
    <!-- The buttons that open each dashboard go here (#28). -->
    <SignOutButton />
  </div>
</template>
