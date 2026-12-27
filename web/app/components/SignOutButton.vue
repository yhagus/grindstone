<script setup lang="ts">
import { LogOut } from "@lucide/vue";

import type { ButtonVariants } from "~/components/ui/button";
import { dashboardMessages } from "~/messages/dashboards";

const { variant = "outline" } = defineProps<{ variant?: ButtonVariants["variant"] }>();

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
    :variant="variant"
    class="aria-disabled:opacity-50"
    :aria-disabled="isSigningOut"
    @click="handleSignOut"
  >
    <LogOut aria-hidden="true" />
    {{ isSigningOut ? messages.signingOut : messages.signOut }}
  </Button>
</template>
