<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { dashboardMessages } from "~/messages/dashboards";

/**
 * The page frame of the dashboard of `identity`, with the switch to the other one. `context` says
 * what the page is about, beside the name of the dashboard. `sidebar` holds the navigation between its
 * pages.
 */
const props = defineProps<{ identity: DashboardIdentity }>();
defineSlots<{ default(): unknown; context?(): unknown; sidebar?(): unknown }>();

const { isSignedIn, activeIdentity, availableIdentities } = useNuxtApp().$session;
const { isSelecting, problem, selectIdentity } = useIdentitySelection();
const messages = useMessages(dashboardMessages);

// Hides the page at once when the session leaves its identity, however long the next one takes to load.
const isOpen = computed(
  () => isSignedIn.value && (!activeIdentity.value || activeIdentity.value === props.identity),
);

const otherIdentity = computed(() =>
  availableIdentities.value.find((identity) => identity !== props.identity),
);
</script>

<template>
  <PageFrame :home-path="HOME_PATHS[identity]" :dashboard-name="messages[identity].name">
    <template v-if="$slots.context && isOpen" #context>
      <slot name="context" />
    </template>
    <template #navigation>
      <Button
        v-if="otherIdentity"
        variant="outline"
        size="sm"
        class="aria-disabled:opacity-50"
        :aria-disabled="isSelecting"
        @click="selectIdentity(otherIdentity)"
      >
        {{ messages[otherIdentity].switchTo }}
      </Button>
    </template>
    <template v-if="$slots.sidebar" #sidebar>
      <slot name="sidebar" />
    </template>

    <Alert v-if="problem" variant="destructive" class="mb-8">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>
    <slot v-if="isOpen" />
  </PageFrame>
</template>
