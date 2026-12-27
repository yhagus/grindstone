<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { apiErrorMessages } from "~/messages/apiErrors";
import { workspaceMessages } from "~/messages/workspaces";

/** Creates a workspace in the name of the Staff user with `userId`, who owns it unless they name another. */
const props = defineProps<{ userId: string }>();

const { $api } = useNuxtApp();
const messages = useMessages(workspaceMessages);
const apiErrors = useMessages(apiErrorMessages);
const openFromHere = useNavigationFromHere();

const name = ref("");
const slug = ref("");
const ownerEmail = ref("");
const createdForOther = shallowRef<{ name: string; ownerEmail: string }>();

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  createdForOther.value = undefined;
  const namedOwner = ownerEmail.value.trim();
  const body = { name: name.value, slug: slug.value, ownerEmail: namedOwner || undefined };
  const workspace = await unwrap($api.POST("/api/v1/workspaces", { body }));

  if (workspace.ownerId === props.userId) {
    await openFromHere(`/${workspace.slug}`);
    return;
  }
  createdForOther.value = { name: workspace.name, ownerEmail: namedOwner };
  name.value = "";
  slug.value = "";
  ownerEmail.value = "";
});
const errors = useWorkspaceFormErrors(error, () => apiErrors.value.invalidEmail);
const { name: nameError, address: addressError, owner: ownerError, problem } = errors;
</script>

<template>
  <div class="space-y-5">
    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>
    <p v-if="createdForOther" role="status" class="wrap-anywhere">
      {{ messages.create.createdFor(createdForOther.name, createdForOther.ownerEmail) }}
    </p>

    <!-- The API validates the fields, so the browser's own messages are turned off. -->
    <form class="max-w-sm space-y-5" novalidate @submit.prevent="submit">
      <WorkspaceFields
        v-model:name="name"
        v-model:slug="slug"
        :name-error="nameError"
        :address-error="addressError"
      />
      <TextField
        v-model="ownerEmail"
        type="email"
        :label="messages.create.ownerEmail"
        name="ownerEmail"
        autocomplete="off"
        :hint="messages.create.ownerHint"
        :error="ownerError"
      />
      <Button type="submit" class="aria-disabled:opacity-50" :aria-disabled="isSubmitting">
        {{ isSubmitting ? messages.create.submitting : messages.create.submit }}
      </Button>
    </form>
  </div>
</template>
