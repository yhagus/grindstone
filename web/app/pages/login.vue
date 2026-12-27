<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { signInMessages } from "~/messages/signIn";

definePageMeta({
  middleware: ({ query }) => {
    if (useNuxtApp().$session.isSignedIn.value) return navigateTo(readReturnPath(query.redirect));
  },
});

const messages = useMessages(signInMessages);
const { describeApiError, describeEmailRejection, localSignInDisabled } = useApiErrorMessages();
useHead({ title: () => messages.value.title });

const route = useRoute();
const { $session } = useNuxtApp();
const completedStep = useSignInNotice();

// The form does not wait for the policy, because nearly every installation accepts passwords.
const { data: admission } = useAdmission();
const isPasswordAccepted = computed(() => admission.value?.localSignInEnabled !== false);
const canRegister = computed(() => {
  const mode = admission.value?.registrationMode;
  return isPasswordAccepted.value && mode !== "closed" && mode !== "invitation_only";
});

// Confirmed once: a later visit to this page is about something else.
onBeforeUnmount(() => {
  completedStep.value = undefined;
});

const email = ref("");
const password = ref("");
const submittedEmail = ref("");

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  submittedEmail.value = email.value.trim();
  await $session.signIn({ email: email.value, password: password.value });
  await navigateTo(readReturnPath(route.query.redirect), { replace: true });
});

const emailError = computed(() => describeEmailRejection(error.value));
const passwordError = computed(() =>
  rejectedFields(error.value).includes("password") ? messages.value.invalidPassword : undefined,
);

/** The address to verify, once the API has refused to sign it in for that reason. */
const unverifiedEmail = computed(() =>
  isRefusal(error.value, "AUTH_EMAIL_NOT_VERIFIED") ? submittedEmail.value : undefined,
);

const problem = computed(() => (error.value ? describeProblem(error.value) : undefined));
const notice = computed(() => {
  if (error.value) return undefined;
  if (completedStep.value) return messages.value.stepCompleted[completedStep.value];

  const { value: endedBy } = $session.endedBy;
  return endedBy ? messages.value.sessionEnded[endedBy] : undefined;
});

/** What to say above the form. Rejected fields and an unverified address have their own messages. */
function describeProblem(failure: unknown): string | undefined {
  if (!(failure instanceof ApiError)) return describeApiError(failure);

  switch (failure.errorCode) {
    case "VALIDATION_FAILED":
    case "AUTH_EMAIL_NOT_VERIFIED":
      return undefined;
    case "AUTH_INVALID_CREDENTIALS":
      return messages.value.invalidCredentials;
    case "AUTH_NO_IDENTITY":
      return messages.value.noIdentity;
    default:
      return describeApiError(failure);
  }
}
</script>

<template>
  <div class="mx-auto max-w-sm space-y-6">
    <h1 class="text-3xl font-semibold tracking-tight">{{ messages.title }}</h1>

    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>
    <div v-else-if="unverifiedEmail" class="rounded-lg border bg-card p-4 text-sm">
      <ResendVerification :email="unverifiedEmail">
        <p role="alert">
          {{ messages.unverified.beforeEmail }}
          <strong class="font-semibold wrap-anywhere">{{ unverifiedEmail }}</strong
          >{{ messages.unverified.afterEmail }}
        </p>
      </ResendVerification>
    </div>
    <Alert v-else-if="notice" role="status">
      <AlertDescription class="text-foreground">{{ notice }}</AlertDescription>
    </Alert>

    <p v-if="!isPasswordAccepted">{{ localSignInDisabled }}</p>
    <!-- The API validates the fields, so the browser's own messages are turned off. -->
    <form v-else class="space-y-5" novalidate @submit.prevent="submit">
      <TextField
        v-model="email"
        :label="messages.email"
        type="email"
        name="email"
        autocomplete="username"
        :error="emailError"
      />
      <TextField
        v-model="password"
        :label="messages.password"
        type="password"
        name="password"
        autocomplete="current-password"
        :error="passwordError"
      />
      <Button
        type="submit"
        size="lg"
        class="w-full aria-disabled:opacity-50"
        :aria-disabled="isSubmitting"
      >
        {{ isSubmitting ? messages.submitting : messages.submit }}
      </Button>
    </form>

    <div v-if="isPasswordAccepted" class="flex flex-wrap justify-between gap-x-6 gap-y-3 text-sm">
      <NuxtLink to="/forgot-password" class="rounded-sm font-medium underline underline-offset-4">
        {{ messages.forgotPassword }}
      </NuxtLink>
      <NuxtLink
        v-if="canRegister"
        to="/register"
        class="rounded-sm font-medium underline underline-offset-4"
      >
        {{ messages.createAccount }}
      </NuxtLink>
    </div>
  </div>
</template>
