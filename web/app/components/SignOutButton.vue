<script setup lang="ts">
import { LogOut } from "@lucide/vue";

import type { ButtonVariants } from "~/components/ui/button";
import { dashboardMessages } from "~/messages/dashboards";

const { variant = "outline" } = defineProps<{ variant?: ButtonVariants["variant"] }>();

const messages = useMessages(dashboardMessages);
const { isSigningOut, signOut } = useSignOut();
</script>

<template>
  <Button
    :variant="variant"
    class="aria-disabled:opacity-50"
    :aria-disabled="isSigningOut"
    @click="signOut"
  >
    <LogOut aria-hidden="true" />
    {{ isSigningOut ? messages.signingOut : messages.signOut }}
  </Button>
</template>
