<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { dashboardMessages } from "~/messages/dashboards";

definePageMeta({ dashboard: "not-chosen" });

const CHOICES: DashboardIdentity[] = ["staff", "administrator"];

const messages = useMessages(dashboardMessages);
const { isSelecting, problem, selectIdentity } = useIdentitySelection();
useHead({ title: () => messages.value.choose.title });
</script>

<template>
  <div class="mx-auto max-w-sm space-y-6">
    <h1 class="text-3xl font-semibold tracking-tight">{{ messages.choose.title }}</h1>
    <p>{{ messages.choose.detail }}</p>

    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>

    <div class="space-y-3">
      <Button
        v-for="identity in CHOICES"
        :key="identity"
        size="lg"
        class="w-full aria-disabled:opacity-50"
        :aria-disabled="isSelecting"
        @click="selectIdentity(identity)"
      >
        {{ messages[identity].title }}
      </Button>
    </div>
    <SignOutButton />
  </div>
</template>
