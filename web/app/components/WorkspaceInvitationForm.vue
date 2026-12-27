<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { workspaceMemberMessages } from "~/messages/workspaceMembers";

/** Invites an address into the workspace and explains how that person finds the invitation. */
const props = defineProps<{ workspaceId: string }>();
const emit = defineEmits<{ issued: [] }>();

const { $api } = useNuxtApp();
const messages = useMessages(workspaceMemberMessages);
const { describeApiError, describeEmailRejection } = useApiErrorMessages();
const titleId = useId();

const email = ref("");
/** Who was invited last. */
const invitedEmail = ref<string>();

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  invitedEmail.value = undefined;
  const request = $api.POST("/api/v1/workspaces/{workspaceId}/invitations", {
    params: { path: { workspaceId: props.workspaceId } },
    body: { email: email.value },
  });
  const invitation = await unwrap(request);

  email.value = "";
  invitedEmail.value = invitation.email;
  emit("issued");
});

const emailError = computed(() =>
  isRefusal(error.value, "WORKSPACE_MEMBER_EXISTS")
    ? messages.value.invite.alreadyMember
    : describeEmailRejection(error.value),
);
const problem = computed(() =>
  error.value && !emailError.value ? describeApiError(error.value) : undefined,
);
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-4">
    <h2 :id="titleId" class="text-xl font-semibold">{{ messages.invite.title }}</h2>

    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>

    <!-- The API validates the field, so the browser's own messages are turned off. -->
    <form class="max-w-sm space-y-5" novalidate @submit.prevent="submit">
      <TextField
        v-model="email"
        :label="messages.invite.email"
        type="email"
        name="email"
        autocomplete="off"
        :hint="messages.invite.hint"
        :error="emailError"
      />
      <Button type="submit" class="aria-disabled:opacity-50" :aria-disabled="isSubmitting">
        {{ isSubmitting ? messages.invite.submitting : messages.invite.submit }}
      </Button>
    </form>

    <div v-if="invitedEmail" role="status" class="space-y-1 text-sm">
      <p class="wrap-anywhere">{{ messages.invite.issued(invitedEmail) }}</p>
      <p>{{ messages.invite.admission }}</p>
    </div>
  </section>
</template>
