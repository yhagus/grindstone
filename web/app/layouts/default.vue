<script setup lang="ts">
import { commonMessages } from "~/messages/common";

const { isSignedIn, activeIdentity } = useNuxtApp().$session;
const messages = useMessages(commonMessages);
</script>

<template>
  <PageFrame home-path="/">
    <template #navigation>
      <nav :aria-label="messages.accountNavigation">
        <NuxtLink v-if="!isSignedIn" to="/login" class="rounded-sm hover:underline">
          {{ messages.signIn }}
        </NuxtLink>
        <!-- No dashboard is open to a user who still has to choose one. -->
        <NuxtLink
          v-else-if="activeIdentity !== 'not-chosen'"
          to="/"
          class="rounded-sm hover:underline"
        >
          {{ messages.dashboard }}
        </NuxtLink>
      </nav>
    </template>
    <slot />
  </PageFrame>
</template>
