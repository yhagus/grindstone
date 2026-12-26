<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { commonMessages } from "~/messages/common";
import { registrationMessages } from "~/messages/registration";

/**
 * Sends a new verification link to `email`, or to an address the visitor enters when it is missing.
 * The slot says why to ask for one. The acknowledgment replaces it.
 */
const props = defineProps<{ email?: string }>();

const { $api } = useNuxtApp();
const common = useMessages(commonMessages);
const messages = useMessages(registrationMessages);
const { describeApiError, describeEmailRejection } = useApiErrorMessages();

const enteredEmail = ref("");
const requestedEmail = ref<string>();
const container = useTemplateRef("container");

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  const email = props.email ?? enteredEmail.value;
  await unwrap($api.POST("/api/v1/auth/email/resend", { body: { email } }));
  requestedEmail.value = email.trim();
});

const emailError = computed(() => describeEmailRejection(error.value));
const problem = computed(() =>
  error.value && !emailError.value ? describeApiError(error.value) : undefined,
);

function handleTryAgain(): void {
  requestedEmail.value = undefined;
}

// The control that had the focus is gone, so continue from the top of what replaced it.
watch(requestedEmail, () => container.value?.focus(), { flush: "post" });
</script>

<template>
  <div ref="container" tabindex="-1" class="space-y-4 outline-none">
    <template v-if="requestedEmail">
      <p>
        {{ messages.resend.sentBeforeEmail }}
        <strong class="font-semibold wrap-anywhere">{{ requestedEmail }}</strong>
        {{ messages.resend.sentAfterEmail }}
      </p>
      <p class="text-muted-foreground">{{ messages.resend.nothingArrived }}</p>
      <Button size="lg" variant="outline" class="w-full" @click="handleTryAgain">{{
        common.tryAgain
      }}</Button>
    </template>

    <template v-else>
      <slot />

      <Alert v-if="problem" variant="destructive">
        <CircleAlert aria-hidden="true" />
        <AlertDescription>{{ problem }}</AlertDescription>
      </Alert>

      <!-- The API validates the fields, so the browser's own messages are turned off. -->
      <form class="space-y-5" novalidate @submit.prevent="submit">
        <TextField
          v-if="email === undefined"
          v-model="enteredEmail"
          :label="messages.email"
          type="email"
          name="email"
          autocomplete="username"
          :error="emailError"
        />
        <Button
          type="submit"
          size="lg"
          variant="outline"
          class="w-full aria-disabled:opacity-50"
          :aria-disabled="isSubmitting"
        >
          {{ isSubmitting ? messages.resend.submitting : messages.resend.submit }}
        </Button>
      </form>
    </template>
  </div>
</template>
