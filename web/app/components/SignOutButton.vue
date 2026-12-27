<script setup lang="ts">
import { dashboardMessages } from "~/messages/dashboards";

const { $session } = useNuxtApp();
const messages = useMessages(dashboardMessages);

const isSigningOut = ref(false);

// The route guard leaves the page once the session has ended.
async function handleSignOut(): Promise<void> {
  if (isSigningOut.value) return;
  isSigningOut.value = true;
  await $session.signOut();
}
</script>

<template>
  <Button
    variant="outline"
    class="aria-disabled:opacity-50"
    :aria-disabled="isSigningOut"
    @click="handleSignOut"
  >
    {{ isSigningOut ? messages.signingOut : messages.signOut }}
  </Button>
</template>
