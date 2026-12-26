<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { authenticationMessages } from "~/messages/authentication";
import { commonMessages } from "~/messages/common";

definePageMeta({ layout: "administrator", dashboard: "administrator" });

const common = useMessages(commonMessages);
const messages = useMessages(authenticationMessages);
const { describeApiError } = useApiErrorMessages();
useHead({ title: () => messages.value.title });

const { $api } = useNuxtApp();
const {
  data: settings,
  error,
  refresh,
} = useAsyncData("admission-settings", () => unwrap($api.GET("/api/v1/settings/admission")));
</script>

<template>
  <div class="space-y-8">
    <div class="space-y-2">
      <h1 class="text-3xl font-semibold tracking-tight">{{ messages.title }}</h1>
      <p class="text-muted-foreground">{{ messages.detail }}</p>
    </div>

    <template v-if="error">
      <Alert variant="destructive">
        <CircleAlert aria-hidden="true" />
        <AlertDescription>{{ describeApiError(error.cause) }}</AlertDescription>
      </Alert>
      <Button @click="refresh()">{{ common.tryAgain }}</Button>
    </template>
    <AdmissionForm v-else-if="settings" :settings="settings" />
    <p v-else role="status" class="text-muted-foreground">{{ messages.loading }}</p>
  </div>
</template>
