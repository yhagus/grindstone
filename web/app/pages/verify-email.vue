<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { registrationMessages } from "~/messages/registration";

definePageMeta({ middleware: "emailed-token" });

const messages = useMessages(registrationMessages);
const { describeApiError } = useApiErrorMessages();
const { $api, $session } = useNuxtApp();
const signInNotice = useSignInNotice();

// Stays here after a failure, so the visitor can try again.
const token = takeEmailedToken();
const isVerified = ref(false);
const heading = useTemplateRef("heading");

// Waits for the visitor instead of verifying on load: mail scanners open links too. One could use up
// the link, or confirm an address that somebody else registered with.
const { isSubmitting, error, submit } = useFormSubmission(async () => {
  if (!token) return;
  await unwrap($api.POST("/api/v1/auth/email/verify", { body: { token } }));

  // The session in this browser may belong to another account, and the sign-in page is only for
  // visitors without one. Verifying an address is no reason to end it.
  if ($session.isSignedIn.value) {
    isVerified.value = true;
    return;
  }
  signInNotice.value = "email-verified";
  await navigateTo("/login", { replace: true });
});

const isLinkRefused = computed(() => isRefusal(error.value, "AUTH_INVALID_TOKEN"));
const linkProblem = computed(() => {
  if (!token) return messages.value.linkMissing;
  // Also the answer to a second attempt when the first one worked but its response got lost.
  if (isLinkRefused.value) return messages.value.linkRefused;
  return undefined;
});

const problem = computed(() => (error.value ? describeApiError(error.value) : undefined));
const title = computed(() => {
  if (isVerified.value) return messages.value.verified.title;
  return linkProblem.value?.title ?? messages.value.verify.title;
});
useHead({ title });

// The button that had the focus is gone, so continue from the top of what replaced it.
watch([isLinkRefused, isVerified], () => heading.value?.focus(), { flush: "post" });
</script>

<template>
  <div class="mx-auto max-w-sm space-y-6">
    <h1 ref="heading" tabindex="-1" class="text-3xl font-semibold tracking-tight outline-none">
      {{ title }}
    </h1>

    <template v-if="isVerified">
      <p>{{ messages.verified.detail }}</p>
      <Button as-child size="lg" class="w-full">
        <NuxtLink to="/">{{ messages.goToDashboard }}</NuxtLink>
      </Button>
    </template>

    <template v-else-if="linkProblem">
      <ResendVerification>
        <p>{{ linkProblem.detail }}</p>
      </ResendVerification>
      <p class="text-sm">
        <NuxtLink to="/login" class="rounded-sm font-medium underline underline-offset-4">
          {{ messages.backToSignIn }}
        </NuxtLink>
      </p>
    </template>

    <template v-else>
      <p>{{ messages.verify.detail }}</p>

      <Alert v-if="problem" variant="destructive">
        <CircleAlert aria-hidden="true" />
        <AlertDescription>{{ problem }}</AlertDescription>
      </Alert>

      <form @submit.prevent="submit">
        <Button
          type="submit"
          size="lg"
          class="w-full aria-disabled:opacity-50"
          :aria-disabled="isSubmitting"
        >
          {{ isSubmitting ? messages.verify.submitting : messages.verify.submit }}
        </Button>
      </form>
    </template>
  </div>
</template>
