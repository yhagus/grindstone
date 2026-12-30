<script setup lang="ts">
import { publicSharingMessages } from "~/messages/publicSharing";

definePageMeta({ layout: "administrator", dashboard: "administrator" });

const messages = useMessages(publicSharingMessages);
useHead({ title: () => messages.value.title });

const { $api } = useNuxtApp();
const {
  answer: settings,
  failure,
  reload,
  show,
} = useSharedAnswer("public-sharing-settings", () =>
  unwrap($api.GET("/api/v1/settings/public-sharing")),
);
// Members publish and withdraw while this page is open, which changes the number of links.
useReadOnReturn(reload);
</script>

<template>
  <div class="space-y-8">
    <PageHeading :title="messages.title" :detail="messages.detail" />
    <LoadFailure v-if="failure" :error="failure" @retry="reload" />
    <PublicSharingForm v-else-if="settings" :settings="settings" @saved="show" />
    <p v-else role="status" class="text-muted-foreground">{{ messages.loading }}</p>
  </div>
</template>
