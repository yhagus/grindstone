<script setup lang="ts">
import { LogOut } from "@lucide/vue";

import type { ButtonVariants } from "~/components/ui/button";
import { dashboardMessages } from "~/messages/dashboards";

const { variant = "outline" } = defineProps<{ variant?: ButtonVariants["variant"] }>();

/** How long signing out waits for the last choices to be saved. */
const SAVE_PATIENCE_MS = 2_000;

const { $session, $settings } = useNuxtApp();
const messages = useMessages(dashboardMessages);

const isSigningOut = ref(false);

// The route guard leaves the page once the session has ended.
async function handleSignOut(): Promise<void> {
  if (isSigningOut.value) return;
  isSigningOut.value = true;
  const saving = Promise.all($settings.accountSettings.value.map((settings) => settings.save()));
  await Promise.race([saving, new Promise((resolve) => setTimeout(resolve, SAVE_PATIENCE_MS))]);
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
