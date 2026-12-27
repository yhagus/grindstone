<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { commonMessages } from "~/messages/common";
import { passwordRecoveryMessages } from "~/messages/passwordRecovery";

const common = useMessages(commonMessages);
const messages = useMessages(passwordRecoveryMessages);
const { describeApiError, describeEmailRejection } = useApiErrorMessages();
useHead({ title: () => messages.value.request.title });

const { $api } = useNuxtApp();

const email = ref("");
const requestedEmail = ref<string>();
const heading = useTemplateRef("heading");

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  await unwrap($api.POST("/api/v1/auth/password/forgot", { body: { email: email.value } }));
  requestedEmail.value = email.value.trim();
});

const emailError = computed(() => describeEmailRejection(error.value));
const problem = computed(() =>
  error.value && !emailError.value ? describeApiError(error.value) : undefined,
);

function handleTryAgain(): void {
  requestedEmail.value = undefined;
}

// The control that had the focus is gone, so continue from the top of what replaced it.
watch(requestedEmail, () => heading.value?.focus(), { flush: "post" });
</script>

<template>
  <div class="mx-auto max-w-sm space-y-6">
    <h1 ref="heading" tabindex="-1" class="text-3xl font-semibold tracking-tight outline-none">
      {{ requestedEmail ? messages.requested.title : messages.request.title }}
    </h1>

    <template v-if="requestedEmail">
      <div class="space-y-3">
        <p>
          {{ messages.requested.beforeEmail }}
          <strong class="font-semibold wrap-anywhere">{{ requestedEmail }}</strong
          >{{ messages.requested.afterEmail }}
        </p>
        <p class="text-muted-foreground">{{ messages.requested.nothingArrived }}</p>
      </div>
      <Button size="lg" variant="outline" class="w-full" @click="handleTryAgain">{{
        common.tryAgain
      }}</Button>
    </template>

    <template v-else>
      <p class="text-muted-foreground">{{ messages.request.detail }}</p>

      <Alert v-if="problem" variant="destructive">
        <CircleAlert aria-hidden="true" />
        <AlertDescription>{{ problem }}</AlertDescription>
      </Alert>

      <!-- The API validates the fields, so the browser's own messages are turned off. -->
      <form class="space-y-5" novalidate @submit.prevent="submit">
        <TextField
          v-model="email"
          :label="messages.request.email"
          type="email"
          name="email"
          autocomplete="username"
          :error="emailError"
        />
        <Button
          type="submit"
          size="lg"
          class="w-full aria-disabled:opacity-50"
          :aria-disabled="isSubmitting"
        >
          {{ isSubmitting ? messages.request.submitting : messages.request.submit }}
        </Button>
      </form>
    </template>

    <p class="text-sm">
      <NuxtLink to="/login" class="rounded-sm font-medium underline underline-offset-4">
        {{ messages.backToSignIn }}
      </NuxtLink>
    </p>
  </div>
</template>
