<script setup lang="ts">
import { systemHealthMessages } from "~/messages/systemHealth";

definePageMeta({ layout: "administrator", dashboard: "administrator" });
const messages = useMessages(systemHealthMessages);
const profile = useLoadedProfile();
useHead({ title: () => messages.value.title });
</script>
<template>
  <div class="max-w-5xl space-y-6">
    <PageHeading :title="messages.title" :detail="messages.detail" />
    <SystemHealth v-if="profile" />
    <AuditHistory v-if="profile?.permissions.includes('audit:export')" />
  </div>
</template>
