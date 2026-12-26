<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import type { components } from "~/generated/api";
import { invitationMessages } from "~/messages/invitations";

/** Invites an address. The token in the answer exists nowhere else, so the parent has to show it. */
const emit = defineEmits<{
  issued: [response: components["schemas"]["v1IssueInvitationResponse"]];
}>();

const { $api } = useNuxtApp();
const messages = useMessages(invitationMessages);
const { describeApiError, describeEmailRejection } = useApiErrorMessages();

const email = ref("");

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  const response = await unwrap($api.POST("/api/v1/invitations", { body: { email: email.value } }));
  email.value = "";
  emit("issued", response);
});

const emailError = computed(() =>
  isRefusal(error.value, "USER_EMAIL_TAKEN")
    ? messages.value.issue.emailTaken
    : describeEmailRejection(error.value),
);
const problem = computed(() => {
  if (!error.value || emailError.value) return undefined;
  if (isRefusal(error.value, "INVITATION_UNAVAILABLE")) return messages.value.issue.unavailable;
  return describeApiError(error.value);
});
</script>

<template>
  <section class="space-y-4">
    <h2 class="text-xl font-semibold">{{ messages.issue.title }}</h2>

    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>

    <!-- The API validates the field, so the browser's own messages are turned off. -->
    <form class="max-w-sm space-y-5" novalidate @submit.prevent="submit">
      <TextField
        v-model="email"
        :label="messages.issue.email"
        type="email"
        name="email"
        autocomplete="off"
        :hint="messages.issue.hint"
        :error="emailError"
      />
      <Button type="submit" class="aria-disabled:opacity-50" :aria-disabled="isSubmitting">
        {{ isSubmitting ? messages.issue.submitting : messages.issue.submit }}
      </Button>
    </form>
  </section>
</template>
