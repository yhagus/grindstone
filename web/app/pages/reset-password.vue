<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { passwordRecoveryMessages } from "~/messages/passwordRecovery";

definePageMeta({ middleware: "emailed-token" });

const messages = useMessages(passwordRecoveryMessages);
const { describeApiError } = useApiErrorMessages();
const { $api, $session } = useNuxtApp();
const signInNotice = useSignInNotice();

// Stays here after a failure, so the visitor can correct the password or try again.
const token = takeEmailedToken();
const password = ref("");
const heading = useTemplateRef("heading");

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  if (!token) return;
  await unwrap(
    $api.POST("/api/v1/auth/password/reset", { body: { token, password: password.value } }),
  );

  // The API has just ended every session of the account. The one in this browser may also belong to
  // someone else, and the sign-in page is only for visitors without a session.
  if ($session.isSignedIn.value) await $session.signOut();
  signInNotice.value = "password-reset";
  await navigateTo("/login", { replace: true });
});

const isLinkRefused = computed(() => isRefusal(error.value, "AUTH_INVALID_TOKEN"));
const linkProblem = computed(() => {
  if (!token) return messages.value.linkMissing;
  // Also the answer to a second attempt when the first one worked but its response got lost.
  if (isLinkRefused.value) return messages.value.linkRefused;
  return undefined;
});

const passwordError = computed(() =>
  rejectedFields(error.value).includes("password")
    ? messages.value.reset.invalidPassword
    : undefined,
);
const problem = computed(() =>
  error.value && !passwordError.value ? describeApiError(error.value) : undefined,
);

const title = computed(() => linkProblem.value?.title ?? messages.value.reset.title);
useHead({ title });

// The form that had the focus is gone, so continue from the top of what replaced it.
watch(isLinkRefused, () => heading.value?.focus(), { flush: "post" });
</script>

<template>
  <div class="mx-auto max-w-sm space-y-6">
    <h1 ref="heading" tabindex="-1" class="text-3xl font-semibold tracking-tight outline-none">
      {{ title }}
    </h1>

    <template v-if="linkProblem">
      <p>{{ linkProblem.detail }}</p>
      <Button as-child size="lg" class="w-full">
        <NuxtLink to="/forgot-password">{{ messages.requestNewLink }}</NuxtLink>
      </Button>
      <p class="text-sm">
        <NuxtLink to="/login" class="rounded-sm font-medium underline underline-offset-4">
          {{ messages.backToSignIn }}
        </NuxtLink>
      </p>
    </template>

    <template v-else>
      <p class="text-muted-foreground">{{ messages.reset.detail }}</p>

      <Alert v-if="problem" variant="destructive">
        <CircleAlert aria-hidden="true" />
        <AlertDescription>{{ problem }}</AlertDescription>
      </Alert>

      <!-- The API validates the fields, so the browser's own messages are turned off. -->
      <form class="space-y-5" novalidate @submit.prevent="submit">
        <TextField
          v-model="password"
          :label="messages.reset.password"
          type="password"
          name="new-password"
          autocomplete="new-password"
          :hint="messages.reset.passwordHint"
          :error="passwordError"
        />
        <Button
          type="submit"
          size="lg"
          class="w-full aria-disabled:opacity-50"
          :aria-disabled="isSubmitting"
        >
          {{ isSubmitting ? messages.reset.submitting : messages.reset.submit }}
        </Button>
      </form>
    </template>
  </div>
</template>
