<script setup lang="ts">
import { commonMessages } from "~/messages/common";

const route = useRoute();
const { isSignedIn, activeIdentity } = useNuxtApp().$session;
const messages = useMessages(commonMessages);

const link = computed(() => {
  if (!isSignedIn.value) return { path: "/login", label: messages.value.signIn };
  // No dashboard is open to a user who still has to choose one.
  if (activeIdentity.value === "not-chosen") return undefined;
  return { path: "/", label: messages.value.dashboard };
});
</script>

<template>
  <PageFrame :is-wide="route.meta.isWide">
    <template #navigation>
      <nav v-if="link" :aria-label="messages.accountNavigation">
        <NuxtLink :to="link.path" class="rounded-sm hover:underline">{{ link.label }}</NuxtLink>
      </nav>
    </template>
    <slot />
  </PageFrame>
</template>
