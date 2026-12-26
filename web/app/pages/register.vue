<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { registrationMessages } from "~/messages/registration";

definePageMeta({
  middleware: () => {
    if (useNuxtApp().$session.isSignedIn.value) return navigateTo("/");
  },
});

const messages = useMessages(registrationMessages);
const { describeApiError, describeEmailRejection } = useApiErrorMessages();
const { $api, $session } = useNuxtApp();
const signInNotice = useSignInNotice();

const name = ref("");
const email = ref("");
const password = ref("");
const isCreated = ref(false);
const heading = useTemplateRef("heading");

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  await unwrap(
    $api.POST("/api/v1/auth/register", {
      body: { name: name.value, email: email.value, password: password.value },
    }),
  );

  // Another tab may have signed in since this page opened. The new account does not replace that
  // session, and the sign-in page is only for visitors without one.
  if ($session.isSignedIn.value) {
    isCreated.value = true;
    return;
  }
  signInNotice.value = "account-created";
  await navigateTo("/login", { replace: true });
});

const nameError = computed(() =>
  rejectedFields(error.value).includes("name") ? messages.value.invalidName : undefined,
);
const emailError = computed(() =>
  isRefusal(error.value, "USER_EMAIL_TAKEN")
    ? messages.value.emailTaken
    : describeEmailRejection(error.value),
);
const passwordError = computed(() =>
  rejectedFields(error.value).includes("password") ? messages.value.invalidPassword : undefined,
);

const problem = computed(() => {
  const hasFieldError = nameError.value || emailError.value || passwordError.value;
  return error.value && !hasFieldError ? describeApiError(error.value) : undefined;
});

const title = computed(() =>
  isCreated.value ? messages.value.created.title : messages.value.title,
);
useHead({ title });

// The form that had the focus is gone, so continue from the top of what replaced it.
watch(isCreated, () => heading.value?.focus(), { flush: "post" });
</script>

<template>
  <div class="mx-auto max-w-sm space-y-6">
    <h1 ref="heading" tabindex="-1" class="text-3xl font-semibold tracking-tight outline-none">
      {{ title }}
    </h1>

    <template v-if="isCreated">
      <p>{{ messages.created.detail }}</p>
      <Button as-child size="lg" class="w-full">
        <NuxtLink to="/">{{ messages.goToDashboard }}</NuxtLink>
      </Button>
    </template>

    <template v-else>
      <Alert v-if="problem" variant="destructive">
        <CircleAlert aria-hidden="true" />
        <AlertDescription>{{ problem }}</AlertDescription>
      </Alert>

      <!-- The API validates the fields, so the browser's own messages are turned off. -->
      <form class="space-y-5" novalidate @submit.prevent="submit">
        <TextField
          v-model="name"
          :label="messages.name"
          name="name"
          autocomplete="name"
          :error="nameError"
        />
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
          name="new-password"
          autocomplete="new-password"
          :hint="messages.passwordHint"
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

      <div class="flex flex-wrap justify-between gap-x-6 gap-y-3 text-sm">
        <NuxtLink to="/login" class="rounded-sm font-medium underline underline-offset-4">
          {{ messages.signInInstead }}
        </NuxtLink>
        <NuxtLink to="/forgot-password" class="rounded-sm font-medium underline underline-offset-4">
          {{ messages.forgotPassword }}
        </NuxtLink>
      </div>
    </template>
  </div>
</template>
