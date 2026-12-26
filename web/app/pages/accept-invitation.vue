<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { invitationMessages } from "~/messages/invitations";

definePageMeta({ middleware: "invitation-token" });

/** What the page shows. Only `form` and `signed-in` can still lead to an account. */
type View =
  | "form"
  | "signed-in"
  | "created"
  | "link-missing"
  | "link-refused"
  | "email-taken"
  | "unavailable";

const messages = useMessages(invitationMessages);
const { describeApiError } = useApiErrorMessages();
const { $api, $session } = useNuxtApp();
const signInNotice = useSignInNotice();

const name = ref("");
const password = ref("");
const acceptance = ref<"pending" | "signing-in" | "kept-other-session">("pending");
const isSigningOut = ref(false);
const heading = useTemplateRef("heading");

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  const token = openedInvitationToken.value;
  if (!token) return;
  const { email } = await unwrap(
    $api.POST("/api/v1/auth/invitations/accept", {
      body: { token, name: name.value, password: password.value },
    }),
  );

  // Another tab may have signed in since the form opened. The new account does not replace that
  // session.
  if ($session.isSignedIn.value) {
    acceptance.value = "kept-other-session";
    return;
  }
  acceptance.value = "signing-in";
  await signInTo(email);
});

/** The invitation is used up by now, so a failure must not suggest accepting it again. */
async function signInTo(email: string): Promise<void> {
  try {
    await $session.signIn({ email, password: password.value });
  } catch {
    signInNotice.value = "invitation-accepted";
    await navigateTo("/login", { replace: true });
    return;
  }
  await navigateTo("/", { replace: true });
}

const view = computed<View>(() => {
  if (acceptance.value === "kept-other-session") return "created";
  if (acceptance.value === "signing-in") return "form";
  if (!openedInvitationToken.value) return "link-missing";
  // Also the answer to a second attempt when the first one worked but its response got lost.
  if (isRefusal(error.value, "AUTH_INVALID_TOKEN")) return "link-refused";
  if (isRefusal(error.value, "USER_EMAIL_TAKEN")) return "email-taken";
  if (isRefusal(error.value, "INVITATION_UNAVAILABLE")) return "unavailable";
  return $session.isSignedIn.value ? "signed-in" : "form";
});

const nameError = computed(() =>
  rejectedFields(error.value).includes("name") ? messages.value.accept.invalidName : undefined,
);
const passwordError = computed(() =>
  rejectedFields(error.value).includes("password")
    ? messages.value.accept.invalidPassword
    : undefined,
);
const problem = computed(() => {
  const hasFieldError = nameError.value || passwordError.value;
  return error.value && !hasFieldError ? describeApiError(error.value) : undefined;
});

const text = computed(() => messages.value.accept.views[view.value]);
useHead({ title: () => text.value.title });

async function handleSignOut(): Promise<void> {
  if (isSigningOut.value) return;
  isSigningOut.value = true;
  await $session.signOut();
  isSigningOut.value = false;
}

// A second link opened in this tab starts over. What happened to the first one is not about it.
watch(openedInvitationToken, () => {
  error.value = undefined;
  acceptance.value = "pending";
});

// The control that had the focus is gone, so continue from the top of what replaced it.
watch(view, () => heading.value?.focus(), { flush: "post" });

onBeforeUnmount(() => {
  openedInvitationToken.value = undefined;
});
</script>

<template>
  <div class="mx-auto max-w-sm space-y-6">
    <h1 ref="heading" tabindex="-1" class="text-3xl font-semibold tracking-tight outline-none">
      {{ text.title }}
    </h1>
    <p>{{ text.detail }}</p>

    <template v-if="view === 'form'">
      <Alert v-if="problem" variant="destructive">
        <CircleAlert aria-hidden="true" />
        <AlertDescription>{{ problem }}</AlertDescription>
      </Alert>

      <!-- The API validates the fields, so the browser's own messages are turned off. -->
      <form class="space-y-5" novalidate @submit.prevent="submit">
        <TextField
          v-model="name"
          :label="messages.accept.name"
          name="name"
          autocomplete="name"
          :error="nameError"
        />
        <TextField
          v-model="password"
          :label="messages.accept.password"
          type="password"
          name="new-password"
          autocomplete="new-password"
          :hint="messages.accept.passwordHint"
          :error="passwordError"
        />
        <Button
          type="submit"
          size="lg"
          class="w-full aria-disabled:opacity-50"
          :aria-disabled="isSubmitting"
        >
          {{ isSubmitting ? messages.accept.submitting : messages.accept.submit }}
        </Button>
      </form>
    </template>

    <div v-else-if="view === 'signed-in'" class="space-y-3">
      <Button
        size="lg"
        class="w-full aria-disabled:opacity-50"
        :aria-disabled="isSigningOut"
        @click="handleSignOut"
      >
        {{ isSigningOut ? messages.accept.signingOut : messages.accept.signOut }}
      </Button>
      <Button as-child size="lg" variant="outline" class="w-full">
        <NuxtLink to="/">{{ messages.accept.staySignedIn }}</NuxtLink>
      </Button>
    </div>

    <Button v-else-if="$session.isSignedIn.value" as-child size="lg" class="w-full">
      <NuxtLink to="/">{{ messages.accept.goToDashboard }}</NuxtLink>
    </Button>
    <Button v-else as-child size="lg" class="w-full">
      <NuxtLink to="/login">{{ messages.accept.goToSignIn }}</NuxtLink>
    </Button>
  </div>
</template>
